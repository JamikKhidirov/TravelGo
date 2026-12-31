param(
    [string]$BaseUrl = "http://localhost:8080",
    [switch]$SkipUserFeatures
)

$ErrorActionPreference = "Stop"
$script:Failed = 0
$script:Passed = 0

function Check([string]$Name, [scriptblock]$Action) {
    try {
        $result = & $Action
        if ($result -eq $false) {
            throw "assertion failed"
        }
        $script:Passed++
        Write-Host "PASS  $Name" -ForegroundColor Green
    } catch {
        $script:Failed++
        Write-Host "FAIL  $Name :: $($_.Exception.Message)" -ForegroundColor Red
    }
}

function Get-Json([string]$Path, [hashtable]$Headers = @{}) {
    return Invoke-RestMethod -Method Get -Uri "$BaseUrl$Path" -Headers $Headers -TimeoutSec 30
}

Check "health" {
    $r = Get-Json "/health"
    $r.success -and $r.data.status -eq "ok" -and $r.data.db -eq "ok"
}

Check "version" {
    $r = Get-Json "/version"
    $r.success -and $r.data.version
}

Check "swagger UI + YAML" {
    $ui = Invoke-WebRequest -UseBasicParsing "$BaseUrl/swagger/index.html" -TimeoutSec 15
    $yaml = Invoke-WebRequest -UseBasicParsing "$BaseUrl/swagger/doc.yaml" -TimeoutSec 15
    $yamlText = if ($yaml.Content -is [byte[]]) { [Text.Encoding]::UTF8.GetString($yaml.Content) } else { [string]$yaml.Content }
    $ui.StatusCode -eq 200 -and $yaml.StatusCode -eq 200 -and
        $yamlText.Contains("/api/v1/favorites") -and $yamlText.Contains("/api/v1/tickets/calendar") -and $yamlText.Contains("/api/v1/price-alerts")
}

Check "sources (142)" {
    $r = Get-Json "/api/v1/sources"
    $r.data.Count -eq 142 -and $r.meta.count -eq 142
}

Check "public tour APIs (wikivoyage + osm_overpass)" {
    $r = Get-Json "/api/v1/sources"
    $wv = $r.data | Where-Object { $_.name -eq "wikivoyage" }
    $osm = $r.data | Where-Object { $_.name -eq "osm_overpass" }
    $wv.kind -eq "public-api" -and -not $wv.requires_api_key -and $wv.destinations -and $wv.tours -and
        $osm.kind -eq "public-api" -and -not $osm.requires_api_key -and $osm.destinations -and $osm.tours
}

Check "destinations / tours / events / packages" {
    (Get-Json "/api/v1/destinations?page_size=2").success -and
    (Get-Json "/api/v1/tours?page_size=2").success -and
    (Get-Json "/api/v1/events?limit=2").success -and
    (Get-Json "/api/v1/cities/Moscow/packages").success
}

Check "tickets with photos" {
    $r = Get-Json "/api/v1/tickets?page_size=3"
    $r.data.Count -gt 0 -and $r.data[0].image_url -and $r.data[0].photos.Count -ge 3
}

Check "ticket search (bilingual) + russian + translate" {
    (Get-Json "/api/v1/tickets/search?q=Moscow&page_size=2").success -and
    (Get-Json "/api/v1/tickets/russian?page_size=2").success -and
    (Get-Json "/api/v1/translate?text=Moscow&to=ru").success
}

Check "hotels with photos" {
    $r = Get-Json "/api/v1/hotels?page_size=3&sort=price_asc"
    $r.data.Count -gt 0 -and $r.data[0].image_url -and $r.data[0].photos.Count -ge 5
}

Check "hotels filters / city / integrations" {
    (Get-Json "/api/v1/hotels/search?q=Sochi&min_rating=4").success -and
    (Get-Json "/api/v1/cities/Moscow/hotels?limit=2").success -and
    (Get-Json "/api/v1/integrations").success
}

Check "ticket price calendar (month + range)" {
    $m = Get-Json "/api/v1/tickets/calendar?month=2027-01&currency=RUB"
    $r = Get-Json "/api/v1/tickets/calendar?from=2027-01-01&to=2027-01-07&origin=Moscow&destination=Sochi"
    $m.success -and $m.data.days.Count -gt 0 -and $m.data.total_offers -gt 0 -and $r.success
}

Check "calendar validation (400)" {
    try {
        Get-Json "/api/v1/tickets/calendar?month=2026-13" | Out-Null
        $false
    } catch {
        [int]$_.Exception.Response.StatusCode -eq 400
    }
}

if (-not $SkipUserFeatures) {
    $email = "smoke_$(Get-Date -Format 'yyyyMMdd_HHmmss')@example.com"
    $password = "Password123!"
    $token = $null

    Check "register + login" {
        $body = @{ email = $email; password = $password; first_name = "Smoke"; last_name = "Test" } | ConvertTo-Json
        $reg = Invoke-RestMethod -Method Post -Uri "$BaseUrl/api/v1/auth/register" -ContentType "application/json" -Body $body
        $script:token = $reg.data.tokens.access_token
        [bool]$script:token
    }

    if ($script:token) {
        $headers = @{ Authorization = "Bearer $($script:token)" }
        $hotelId = $null
        $ticketId = $null

        Check "favorites add/list/delete" {
            $script:hotelId = (Get-Json "/api/v1/hotels?page_size=1").data[0].id
            $script:ticketId = (Get-Json "/api/v1/tickets?page_size=1").data[0].id
            $body = @{ entity_type = "hotel"; entity_id = $script:hotelId } | ConvertTo-Json
            $created = Invoke-RestMethod -Method Post -Uri "$BaseUrl/api/v1/favorites" -Headers $headers -ContentType "application/json" -Body $body
            $list = Get-Json "/api/v1/favorites?entity_type=hotel" $headers
            $deleted = Invoke-RestMethod -Method Delete -Uri "$BaseUrl/api/v1/favorites/$($created.data.id)" -Headers $headers
            $list.meta.total -ge 1 -and $list.data[0].entity.photos.Count -ge 5 -and $deleted.success
        }

        $alertId = $null
        Check "price alert create/get/update/check/delete" {
            $body = @{
                kind = "ticket"; origin_city = "Moscow"; destination_city = "Sochi";
                type = "flight"; currency = "RUB"; target_price = 999999
            } | ConvertTo-Json
            $created = Invoke-RestMethod -Method Post -Uri "$BaseUrl/api/v1/price-alerts" -Headers $headers -ContentType "application/json" -Body $body
            $script:alertId = $created.data.id
            $got = Get-Json "/api/v1/price-alerts/$($script:alertId)" $headers
            $patch = @{ active = $true; target_price = 888888 } | ConvertTo-Json
            $updated = Invoke-RestMethod -Method Patch -Uri "$BaseUrl/api/v1/price-alerts/$($script:alertId)" -Headers $headers -ContentType "application/json" -Body $patch
            $checked = Invoke-RestMethod -Method Post -Uri "$BaseUrl/api/v1/price-alerts/$($script:alertId)/check" -Headers $headers
            $deleted = Invoke-RestMethod -Method Delete -Uri "$BaseUrl/api/v1/price-alerts/$($script:alertId)" -Headers $headers
            $got.success -and $updated.data.target_price -eq 888888 -and $checked.data.triggered -and $deleted.success
        }

        Write-Host "Temp user created by smoke test: $email" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "Smoke result: $script:Passed passed, $script:Failed failed"
if ($script:Failed -gt 0) { exit 1 }
