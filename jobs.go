package alicercelabs

import (
	"context"
	"net/url"
	"strconv"
)

// CronService is the client's scheduled-jobs API, client.Cron. Every job
// runs a WASM function the same account already deployed with
// Functions.Deploy. Docker images and git repos are no longer accepted.
// See https://alicercelabs.com.br/apis/cron.
type CronService struct{ c *Client }

// CronImageTypeFunction is the only image_type the API accepts, and its
// default when omitted. "image" and "git" return 400.
const CronImageTypeFunction = "function"

// CronJob is a scheduled job, as a generic map. Fields accepted by
// Create/Update:
//
//   - name (required), description
//   - schedule (required): a 5-field cron expression, e.g. "0 9 * * 1-5"
//   - image_type: CronImageTypeFunction ("function"), the default
//   - image_source (required): name of a function this account deployed
//     with Functions.Deploy; 400 if it doesn't exist
//   - command: becomes the function's arguments (os.Args[1:]), split on
//     spaces
//   - env_vars: map[string]string, exposed to the function as WASI
//     environment variables
//   - memory_limit: default "64m", max "256m"
//   - timeout_sec: default 60, max 900
//   - missed_runs: "skip" (default) or "run_once"
//   - allow_concurrent: bool
//   - cpu_limit: accepted for compatibility, ignored
//
// An account can have at most 20 active jobs. The function gets
// {"job_id","job_name","scheduled_at"} on stdin, exit code 0 means
// success, and it has no filesystem. Outbound HTTP(S) goes through the
// alicerce.http_request host function (public IPs only, ports 80/443);
// the docs page has the ABI and a Go example.
type CronJob map[string]any

// maxPageSize is the largest limit the Cron and UpTime list endpoints
// accept.
const maxPageSize = 200

func pageQuery(limit, offset int) url.Values {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return q
}

// listAll walks a limit/offset endpoint until a short page comes back.
func listAll[T any](ctx context.Context, page func(ctx context.Context, limit, offset int) ([]T, error)) ([]T, error) {
	all := make([]T, 0)
	for offset := 0; ; offset += maxPageSize {
		items, err := page(ctx, maxPageSize, offset)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(items) < maxPageSize {
			return all, nil
		}
	}
}

// Create creates a scheduled job.
func (s *CronService) Create(ctx context.Context, job CronJob) (CronJob, error) {
	body, err := jsonBody(job)
	if err != nil {
		return nil, err
	}
	var out CronJob
	if err := s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/cron/jobs", nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns every active job for this client, following the API's
// pagination until the last page.
func (s *CronService) List(ctx context.Context) ([]CronJob, error) {
	return listAll(ctx, s.ListPage)
}

// ListPage returns one page of jobs, newest first. limit is 1-200 (0 uses
// the API default of 50).
func (s *CronService) ListPage(ctx context.Context, limit, offset int) ([]CronJob, error) {
	var out []CronJob
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cron/jobs", pageQuery(limit, offset), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one job by id.
func (s *CronService) Get(ctx context.Context, id string) (CronJob, error) {
	var out CronJob
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cron/jobs/"+pathSeg(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update replaces a job's fields — this is PUT semantics (the whole
// record), not a partial patch. Pass every field Create requires, not
// just the one you're changing, or the API rejects the request the same
// way it would reject an incomplete Create.
func (s *CronService) Update(ctx context.Context, id string, fields CronJob) (CronJob, error) {
	body, err := jsonBody(fields)
	if err != nil {
		return nil, err
	}
	var out CronJob
	if err := s.c.doJSON(ctx, "PUT", s.c.APIBase, "/api/v1/cron/jobs/"+pathSeg(id), nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a job.
func (s *CronService) Delete(ctx context.Context, id string) error {
	return s.c.doJSON(ctx, "DELETE", s.c.APIBase, "/api/v1/cron/jobs/"+pathSeg(id), nil, nil, nil)
}

// Trigger runs a job right now, outside its schedule. It's a POST, so the
// SDK never retries it on its own.
func (s *CronService) Trigger(ctx context.Context, id string) error {
	return s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/cron/jobs/"+pathSeg(id)+"/trigger", nil, nil, nil)
}

// WorkerStatus reports whether the cron daemon is running.
func (s *CronService) WorkerStatus(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cron/worker/status", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkerStart starts the cron daemon. Admin only: any other account gets
// 403 (IsForbidden).
func (s *CronService) WorkerStart(ctx context.Context) error {
	return s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/cron/worker/start", nil, nil, nil)
}

// WorkerStop stops the cron daemon. Admin only: any other account gets
// 403 (IsForbidden).
func (s *CronService) WorkerStop(ctx context.Context) error {
	return s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/cron/worker/stop", nil, nil, nil)
}

// UpTimeService is the client's uptime-monitoring API — client.UpTime.
type UpTimeService struct{ c *Client }

// UpTimeMonitor is a monitored URL.
type UpTimeMonitor map[string]any

// Create creates a monitor. fields can include method, expected_status,
// interval_sec, timeout_sec.
func (s *UpTimeService) Create(ctx context.Context, urlToMonitor string, fields UpTimeMonitor) (UpTimeMonitor, error) {
	payload := UpTimeMonitor{"url": urlToMonitor}
	for k, v := range fields {
		payload[k] = v
	}
	body, err := jsonBody(payload)
	if err != nil {
		return nil, err
	}
	var out UpTimeMonitor
	if err := s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/uptime/monitors", nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns every monitor for this client, following the API's
// pagination until the last page.
func (s *UpTimeService) List(ctx context.Context) ([]UpTimeMonitor, error) {
	return listAll(ctx, s.ListPage)
}

// ListPage returns one page of monitors. limit is 1-200 (0 uses the API
// default of 50).
func (s *UpTimeService) ListPage(ctx context.Context, limit, offset int) ([]UpTimeMonitor, error) {
	var out []UpTimeMonitor
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/uptime/monitors", pageQuery(limit, offset), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one monitor by id.
func (s *UpTimeService) Get(ctx context.Context, id string) (UpTimeMonitor, error) {
	var out UpTimeMonitor
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/uptime/monitors/"+pathSeg(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update replaces a monitor's fields — same PUT-is-whole-resource-replace
// deal as CronService.Update: pass every field Create requires.
func (s *UpTimeService) Update(ctx context.Context, id string, fields UpTimeMonitor) (UpTimeMonitor, error) {
	body, err := jsonBody(fields)
	if err != nil {
		return nil, err
	}
	var out UpTimeMonitor
	if err := s.c.doJSON(ctx, "PUT", s.c.APIBase, "/api/v1/uptime/monitors/"+pathSeg(id), nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a monitor.
func (s *UpTimeService) Delete(ctx context.Context, id string) error {
	return s.c.doJSON(ctx, "DELETE", s.c.APIBase, "/api/v1/uptime/monitors/"+pathSeg(id), nil, nil, nil)
}

// Checks returns the 50 most recent checks for one monitor, newest
// first. Use ChecksN for up to 200.
func (s *UpTimeService) Checks(ctx context.Context, id string) ([]map[string]any, error) {
	return s.ChecksN(ctx, id, 0)
}

// ChecksN returns the n most recent checks, newest first. n is 1-200 (0
// uses the API default of 50). The API doesn't page past that.
func (s *UpTimeService) ChecksN(ctx context.Context, id string, n int) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/uptime/monitors/"+pathSeg(id)+"/checks", pageQuery(n, 0), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkerStatus reports whether the uptime daemon is running.
func (s *UpTimeService) WorkerStatus(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/uptime/worker/status", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkerStart starts the uptime daemon. Admin only: any other account
// gets 403 (IsForbidden).
func (s *UpTimeService) WorkerStart(ctx context.Context) error {
	return s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/uptime/worker/start", nil, nil, nil)
}

// WorkerStop stops the uptime daemon. Admin only: any other account gets
// 403 (IsForbidden).
func (s *UpTimeService) WorkerStop(ctx context.Context) error {
	return s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/uptime/worker/stop", nil, nil, nil)
}
