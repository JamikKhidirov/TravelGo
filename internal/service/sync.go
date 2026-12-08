package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
	"go-travel/internal/repository"
)

// ErrSyncInProgress is returned when a sync run is already executing. The
// scheduler and the admin endpoint share the same lock, so a manual trigger can
// never overlap with a background run.
var ErrSyncInProgress = errors.New("sync already in progress")

type SyncService struct {
	repo    *repository.TravelRepository
	sources []Source

	mu      sync.Mutex
	running bool
}

type Source interface {
	Name() string
	FetchDestinations(context.Context) ([]model.Destination, error)
	FetchTours(context.Context) ([]model.Tour, error)
}

// SourceDescriber is implemented by sources that can describe themselves for
// the GET /api/v1/sources endpoint.
type SourceDescriber interface {
	Describe() model.SourceInfo
}

type TicketSource interface {
	FetchTickets(context.Context) ([]model.Ticket, error)
}

// Sources returns metadata about every configured source, in registration
// order. Sources that do not implement SourceDescriber get a safe default.
func (s *SyncService) Sources() []model.SourceInfo {
	out := make([]model.SourceInfo, 0, len(s.sources))
	for _, src := range s.sources {
		if d, ok := src.(SourceDescriber); ok {
			out = append(out, d.Describe())
			continue
		}
		info := model.SourceInfo{
			Name:           src.Name(),
			Kind:           "msp",
			RequiresAPIKey: false,
			Destinations:   true,
			Tours:          true,
		}
		if _, ok := src.(TicketSource); ok {
			info.Tickets = true
		}
		out = append(out, info)
	}
	return out
}

// SourceResult describes one source inside a sync report.
type SourceResult struct {
	Source       string `json:"source"`
	Destinations int    `json:"destinations"`
	Tours        int    `json:"tours"`
	Tickets      int    `json:"tickets"`
	Records      int    `json:"records"`
	Failed       int    `json:"failed"`
	DurationMS   int64  `json:"duration_ms"`
	Error        string `json:"error,omitempty"`
}

// SyncReport is returned by the sync endpoints and written to the log.
type SyncReport struct {
	StartedAt  time.Time      `json:"started_at"`
	FinishedAt time.Time      `json:"finished_at"`
	DurationMS int64          `json:"duration_ms"`
	Records    int            `json:"records"`
	Failed     int            `json:"failed"`
	Sources    []SourceResult `json:"sources"`
}

func NewSyncService(repo *repository.TravelRepository, sources ...Source) *SyncService {
	return &SyncService{repo: repo, sources: sources}
}

// SyncAll keeps the historical signature: it runs a full sync and returns an
// error only when every source failed. Partial failures are visible in the
// report returned by SyncAllReport.
func (s *SyncService) SyncAll(ctx context.Context) error {
	report, err := s.SyncAllReport(ctx)
	if err != nil {
		return err
	}
	if report.Failed > 0 && report.Records == 0 {
		return fmt.Errorf("all %d sources failed", report.Failed)
	}
	return nil
}

// SyncAllReport fetches every configured source and returns a per-source
// summary. A second concurrent call gets ErrSyncInProgress immediately.
func (s *SyncService) SyncAllReport(ctx context.Context) (*SyncReport, error) {
	if !s.tryStart() {
		return nil, ErrSyncInProgress
	}
	defer s.finish()

	report := &SyncReport{
		StartedAt: time.Now(),
		Sources:   make([]SourceResult, 0, len(s.sources)),
	}
	if len(s.sources) == 0 {
		report.FinishedAt = time.Now()
		return report, errors.New("no sync sources configured")
	}

	for _, src := range s.sources {
		res := s.syncSource(ctx, src)
		report.Records += res.Records
		report.Failed += res.Failed
		report.Sources = append(report.Sources, res)
		if res.Error != "" {
			slog.Warn("sync source failed", "source", res.Source, "err", res.Error)
		}
	}

	report.FinishedAt = time.Now()
	report.DurationMS = report.FinishedAt.Sub(report.StartedAt).Milliseconds()
	return report, nil
}

func (s *SyncService) tryStart() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return false
	}
	s.running = true
	return true
}

func (s *SyncService) finish() {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
}

func (s *SyncService) syncSource(ctx context.Context, src Source) SourceResult {
	started := time.Now()
	res := SourceResult{Source: src.Name()}

	job := &model.SyncJob{
		ID:        uuid.New(),
		Source:    src.Name(),
		Status:    "running",
		CreatedAt: started,
		UpdatedAt: started,
	}
	if err := s.repo.CreateSyncJob(ctx, job); err != nil {
		res.Error = fmt.Sprintf("create sync job: %v", err)
		res.DurationMS = time.Since(started).Milliseconds()
		return res
	}

	failJob := func(err error) SourceResult {
		_ = s.repo.UpdateSyncJob(ctx, job.ID, "failed", res.Records, err.Error())
		res.Error = err.Error()
		res.DurationMS = time.Since(started).Milliseconds()
		return res
	}

	dests, err := src.FetchDestinations(ctx)
	if err != nil {
		return failJob(fmt.Errorf("fetch destinations: %w", err))
	}
	destIDs := make([]uuid.UUID, 0, len(dests))
	for i := range dests {
		if err := s.repo.CreateDestination(ctx, &dests[i]); err != nil {
			res.Failed++
			continue
		}
		destIDs = append(destIDs, dests[i].ID)
		res.Destinations++
		res.Records++
	}

	tours, err := src.FetchTours(ctx)
	if err != nil {
		return failJob(fmt.Errorf("fetch tours: %w", err))
	}
	for i := range tours {
		if len(destIDs) > 0 {
			tours[i].DestinationID = destIDs[i%len(destIDs)]
		} else {
			tours[i].DestinationID = uuid.Nil
		}
		if err := s.repo.CreateTour(ctx, &tours[i]); err != nil {
			res.Failed++
			continue
		}
		res.Tours++
		res.Records++
	}

	if ts, ok := src.(TicketSource); ok {
		tickets, err := ts.FetchTickets(ctx)
		if err != nil {
			return failJob(fmt.Errorf("fetch tickets: %w", err))
		}
		for i := range tickets {
			if err := s.repo.CreateTicket(ctx, &tickets[i]); err != nil {
				res.Failed++
				continue
			}
			res.Tickets++
			res.Records++
		}
	}

	status := "completed"
	jobErr := ""
	if res.Failed > 0 && res.Records == 0 {
		status = "failed"
		jobErr = fmt.Sprintf("all %d records failed", res.Failed)
		res.Error = jobErr
	}
	if err := s.repo.UpdateSyncJob(ctx, job.ID, status, res.Records, jobErr); err != nil {
		res.Error = fmt.Sprintf("update sync job: %v", err)
	}
	res.DurationMS = time.Since(started).Milliseconds()
	return res
}

// StartScheduler launches the background sync loop. It runs immediately when
// onStart is true, then every interval until ctx is cancelled. An interval <= 0
// disables the periodic part.
func (s *SyncService) StartScheduler(ctx context.Context, interval time.Duration, onStart bool, timeout time.Duration) {
	run := func(trigger string) {
		if timeout <= 0 {
			timeout = 2 * time.Minute
		}
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		report, err := s.SyncAllReport(runCtx)
		if errors.Is(err, ErrSyncInProgress) {
			slog.Info("sync skipped, another run is in progress", "trigger", trigger)
			return
		}
		if err != nil {
			slog.Error("sync run failed", "trigger", trigger, "err", err)
			return
		}
		slog.Info("sync run finished",
			"trigger", trigger,
			"records", report.Records,
			"failed", report.Failed,
			"sources", len(report.Sources),
			"duration_ms", report.DurationMS,
		)
	}

	if onStart {
		go run("startup")
	}
	if interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run("schedule")
			}
		}
	}()
}

func (s *SyncService) GetJobs(ctx context.Context) ([]model.SyncJob, error) {
	return s.repo.GetSyncJobs(ctx, 100)
}

func (s *SyncService) GetJobsBySource(ctx context.Context, source string) ([]model.SyncJob, error) {
	jobs, err := s.repo.GetSyncJobs(ctx, 100)
	if err != nil {
		return nil, err
	}
	var filtered []model.SyncJob
	for _, j := range jobs {
		if source == "" || j.Source == source {
			filtered = append(filtered, j)
		}
	}
	return filtered, nil
}

var _ interface {
	SyncAll(context.Context) error
} = (*SyncService)(nil)
