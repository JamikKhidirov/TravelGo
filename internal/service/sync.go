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
	repo         *repository.TravelRepository
	sources      []Source
	integrations []IntegrationMeta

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

// HotelSource is implemented by sources that provide bookable hotels with
// photo galleries.
type HotelSource interface {
	FetchHotels(context.Context) ([]model.Hotel, error)
}

// Pinger is implemented by external connectors that can verify connectivity.
type Pinger interface {
	Ping(context.Context) error
}

// IntegrationMeta describes a configured external connector. It is kept in
// sync with the corresponding Source in the sources list.
type IntegrationMeta struct {
	Name             string   `json:"name"`
	Protocol         string   `json:"protocol"`
	URL              string   `json:"url"`
	Enabled          bool     `json:"enabled"`
	APIKeyConfigured bool     `json:"api_key_configured"`
	Capabilities     []string `json:"capabilities"`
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
		if _, ok := src.(HotelSource); ok {
			info.Hotels = true
		}
		out = append(out, info)
	}
	return out
}

// SetIntegrations stores metadata for configured external connectors.
func (s *SyncService) SetIntegrations(metas []IntegrationMeta) {
	s.integrations = append([]IntegrationMeta(nil), metas...)
}

// Integrations returns metadata about configured external connectors.
func (s *SyncService) Integrations() []IntegrationMeta {
	return append([]IntegrationMeta(nil), s.integrations...)
}

// TestSource pings an external source by name and returns "ok" or an error.
func (s *SyncService) TestSource(ctx context.Context, name string) (string, error) {
	for _, m := range s.integrations {
		if m.Name == name && !m.Enabled {
			return "", fmt.Errorf("integration %q is disabled", name)
		}
	}
	for _, src := range s.sources {
		if src.Name() != name {
			continue
		}
		if p, ok := src.(Pinger); ok {
			if err := p.Ping(ctx); err != nil {
				return "failed", err
			}
		}
		return "ok", nil
	}
	return "", fmt.Errorf("source %q not found", name)
}

// SyncSource runs a sync for a single configured source by name.
func (s *SyncService) SyncSource(ctx context.Context, name string) (*SourceResult, error) {
	if !s.tryStart() {
		return nil, ErrSyncInProgress
	}
	defer s.finish()
	for _, src := range s.sources {
		if src.Name() == name {
			res := s.syncSource(ctx, src)
			return &res, nil
		}
	}
	return nil, fmt.Errorf("source %q not found", name)
}

// SourceResult describes one source inside a sync report.
type SourceResult struct {
	Source       string `json:"source"`
	Destinations int    `json:"destinations"`
	Tours        int    `json:"tours"`
	Tickets      int    `json:"tickets"`
	Hotels       int    `json:"hotels"`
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

// resolveTourDestination keeps the historical modulo assignment for adapters
// that leave DestinationID empty, while letting sources with multiple tours per
// destination link each tour to the exact city it belongs to. adapter-provided
// UUIDs are mapped to the IDs actually stored in PostgreSQL (upsert returns the
// existing row ID when a destination already exists).
func resolveTourDestination(want uuid.UUID, idMap map[uuid.UUID]uuid.UUID, destIDs []uuid.UUID, index int) uuid.UUID {
	if len(destIDs) == 0 {
		return uuid.Nil
	}
	if want != uuid.Nil {
		if mapped, ok := idMap[want]; ok {
			return mapped
		}
		for _, id := range destIDs {
			if id == want {
				return id
			}
		}
	}
	return destIDs[index%len(destIDs)]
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
		jobCtx, cancel := jobUpdateContext(ctx)
		_ = s.repo.UpdateSyncJob(jobCtx, job.ID, "failed", res.Records, err.Error())
		cancel()
		res.Error = err.Error()
		res.DurationMS = time.Since(started).Milliseconds()
		return res
	}

	dests, err := src.FetchDestinations(ctx)
	if err != nil {
		return failJob(fmt.Errorf("fetch destinations: %w", err))
	}
	destIDs := make([]uuid.UUID, 0, len(dests))
	destIDMap := make(map[uuid.UUID]uuid.UUID, len(dests))
	for i := range dests {
		originalID := dests[i].ID
		if err := s.repo.CreateDestination(ctx, &dests[i]); err != nil {
			res.Failed++
			continue
		}
		destIDs = append(destIDs, dests[i].ID)
		if originalID != uuid.Nil {
			destIDMap[originalID] = dests[i].ID
		}
		res.Destinations++
		res.Records++
	}

	tours, err := src.FetchTours(ctx)
	if err != nil {
		return failJob(fmt.Errorf("fetch tours: %w", err))
	}
	for i := range tours {
		tours[i].DestinationID = resolveTourDestination(tours[i].DestinationID, destIDMap, destIDs, i)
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
			// Every ticket must carry photos, including offers from base
			// adapters that predate the photo gallery fields.
			if tickets[i].ImageURL == "" || len(tickets[i].Photos) == 0 {
				gallery := model.PhotoGallery(tickets[i].Source+":"+tickets[i].ExternalID, 3)
				if tickets[i].ImageURL == "" {
					tickets[i].ImageURL = gallery[0]
				}
				if len(tickets[i].Photos) == 0 {
					tickets[i].Photos = gallery
				}
			}
			if err := s.repo.CreateTicket(ctx, &tickets[i]); err != nil {
				res.Failed++
				continue
			}
			res.Tickets++
			res.Records++
		}
	}

	if hs, ok := src.(HotelSource); ok {
		hotels, err := hs.FetchHotels(ctx)
		if err != nil {
			return failJob(fmt.Errorf("fetch hotels: %w", err))
		}
		for i := range hotels {
			if hotels[i].ImageURL == "" || len(hotels[i].Photos) == 0 {
				gallery := model.PhotoGallery(hotels[i].Source+":"+hotels[i].ExternalID, 5)
				if hotels[i].ImageURL == "" {
					hotels[i].ImageURL = gallery[0]
				}
				if len(hotels[i].Photos) == 0 {
					hotels[i].Photos = gallery
				}
			}
			if err := s.repo.CreateHotel(ctx, &hotels[i]); err != nil {
				res.Failed++
				continue
			}
			res.Hotels++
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
	jobCtx, cancel := jobUpdateContext(ctx)
	updateErr := s.repo.UpdateSyncJob(jobCtx, job.ID, status, res.Records, jobErr)
	cancel()
	if updateErr != nil {
		res.Error = fmt.Sprintf("update sync job: %v", updateErr)
	}
	res.DurationMS = time.Since(started).Milliseconds()
	return res
}

// jobUpdateContext detaches the short sync-job status update from an expired
// run context, so a timed-out source is marked failed instead of staying
// "running" forever in the sync history.
func jobUpdateContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx.Err() == nil {
		return ctx, func() {}
	}
	return context.WithTimeout(context.Background(), 5*time.Second)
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
