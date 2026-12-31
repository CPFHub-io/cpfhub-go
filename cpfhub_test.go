package cpfhub

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient starts a local mock server. No network calls to CPFHub, no credits.
func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return New("test-key", WithBaseURL(srv.URL)), &calls
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestLookup(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/cpf/12345678909" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("missing x-api-key")
		}
		if r.Header.Get("Authorization") != "" {
			t.Errorf("must not send Authorization")
		}
		if r.Header.Get("User-Agent") != "cpfhub-go/"+Version {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{
			"cpf": "12345678909", "name": "Fulano de Tal", "nameUpper": "FULANO DE TAL", "gender": "M",
			"birthDate": "15/06/1990", "day": 15, "month": 6, "year": 1990,
		}})
	})
	p, err := c.Lookup(context.Background(), "123.456.789-09")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Fulano de Tal" || p.Gender != "M" || p.BirthDate != "15/06/1990" || p.Year != 1990 {
		t.Fatalf("unexpected %+v", p)
	}
}

func TestLookupInvalidCPFNoRequest(t *testing.T) {
	c, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {})
	if _, err := c.Lookup(context.Background(), "123"); !errors.Is(err, ErrInvalidCPF) {
		t.Fatalf("want ErrInvalidCPF, got %v", err)
	}
	if atomic.LoadInt32(calls) != 0 {
		t.Fatal("request was sent")
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status  int
		body    string
		target  error
		message string
	}{
		{400, `{"success":false,"data":null,"error":{"message":"CPF inválido. Deve conter 11 dígitos."}}`, ErrBadRequest, "CPF inválido. Deve conter 11 dígitos."},
		{401, `{"success":false,"error":"API Key inválida"}`, ErrUnauthorized, "API Key inválida"},
		{403, `{"success":false,"error":"Limite de créditos excedido"}`, ErrForbidden, "Limite de créditos excedido"},
		{404, `{"success":false,"data":null,"error":{"message":"CPF não encontrado na base de dados"}}`, ErrNotFound, "CPF não encontrado na base de dados"},
		{422, `{"success":false,"data":null,"error":{"message":"CPF inválido. Dígito verificador incorreto."}}`, ErrUnprocessable, "CPF inválido. Dígito verificador incorreto."},
		{503, `{"success":false,"error":"usage_unavailable","message":"Não foi possível verificar o saldo de créditos. Tente novamente."}`, ErrInternalError, "Não foi possível verificar o saldo de créditos. Tente novamente."},
	}
	for _, tc := range cases {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		_, err := c.Lookup(context.Background(), "12345678909")
		if !errors.Is(err, tc.target) {
			t.Errorf("%d: want %v, got %v", tc.status, tc.target, err)
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Message != tc.message {
			t.Errorf("%d: bad APIError %+v", tc.status, apiErr)
		}
	}
}

func TestRateLimitRetryAfterNoRetry(t *testing.T) {
	c, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "12")
		writeJSON(w, 429, map[string]interface{}{"success": false, "data": nil, "error": map[string]string{"message": "Limite"}})
	})
	_, err := c.Lookup(context.Background(), "12345678909")
	var apiErr *APIError
	if !errors.Is(err, ErrRateLimited) || !errors.As(err, &apiErr) || apiErr.RetryAfter != 12*time.Second {
		t.Fatalf("got %v", err)
	}
	if atomic.LoadInt32(calls) != 1 {
		t.Fatalf("retried: %d calls", atomic.LoadInt32(calls))
	}
}

func TestLookupRealtime(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cpf/realtime" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type %q", r.Header.Get("Content-Type"))
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["cpf"] != "12345678909" || body["birthDate"] != "15/06/1990" {
			t.Errorf("body %v", body)
		}
		writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{
			"cpf": "12345678909", "name": "FULANO DE TAL", "birthDate": "15/06/1990", "deathYear": nil,
			"situation": "REGULAR", "controlCode": "A1B2.C3D4.E5F6.7890",
		}})
	})
	r, err := c.LookupRealtime(context.Background(), "123.456.789-09", "15061990")
	if err != nil {
		t.Fatal(err)
	}
	if r.Situation != "REGULAR" || r.DeathYear != nil || r.ControlCode != "A1B2.C3D4.E5F6.7890" || r.ValidationURL != "" {
		t.Fatalf("unexpected %+v", r)
	}
}

func TestLookupRealtimeDeathYear(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{"situation": "TITULAR FALECIDO", "deathYear": 2020}})
	})
	r, err := c.LookupRealtime(context.Background(), "12345678909", "1950-01-02")
	if err != nil || r.DeathYear == nil || *r.DeathYear != 2020 {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestLookupRealtimeDefaults(t *testing.T) {
	c := New("k")
	if c.RealtimeTimeout < 60*time.Second {
		t.Fatalf("realtime timeout %s", c.RealtimeTimeout)
	}
	if _, err := c.LookupRealtime(context.Background(), "12345678909", "1990/06/15"); !errors.Is(err, ErrInvalidBirthDate) {
		t.Fatalf("want ErrInvalidBirthDate, got %v", err)
	}
}

func TestLookupRealtimeErrorsNotRetried(t *testing.T) {
	for _, status := range []int{422, 502, 503} {
		c, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, status, map[string]interface{}{"success": false, "data": nil, "error": map[string]string{"message": "x"}})
		})
		_, err := c.LookupRealtime(context.Background(), "12345678909", "15/06/1990")
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
			t.Errorf("%d: got %v", status, err)
		}
		if atomic.LoadInt32(calls) != 1 {
			t.Errorf("%d: %d calls", status, atomic.LoadInt32(calls))
		}
	}
}

func TestLookupRealtimeTimeoutNotRetried(t *testing.T) {
	release := make(chan struct{})
	c, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	defer close(release)
	c.RealtimeTimeout = 50 * time.Millisecond
	_, err := c.LookupRealtime(context.Background(), "12345678909", "15/06/1990")
	if !errors.Is(err, ErrTimeout) || !strings.Contains(err.Error(), "do not retry") {
		t.Fatalf("got %v", err)
	}
	if atomic.LoadInt32(calls) != 1 {
		t.Fatalf("%d calls", atomic.LoadInt32(calls))
	}
}

func TestQuota(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/quota" {
			t.Errorf("path %s", r.URL.Path)
		}
		writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{
			"plan": "Básico", "remainingCredits": 750, "usedCredits": 250.5, "billingStatus": "active", "userId": "u", "email": "e@x.com",
		}})
	})
	q, err := c.Quota(context.Background())
	if err != nil || q.RemainingCredits != 750 || q.UsedCredits != 250.5 || q.Plan != "Básico" {
		t.Fatalf("got %+v %v", q, err)
	}
}

func TestBulk(t *testing.T) {
	var polls int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/cpf/bulk":
			var body map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["fileName"] != "x.csv" || len(body["cpfs"].([]interface{})) != 2 {
				t.Errorf("body %v", body)
			}
			writeJSON(w, 202, map[string]interface{}{"success": true, "data": map[string]interface{}{"jobId": "job-1", "status": "processing", "totalRecords": 2, "invalid": 0}})
		case r.Method == http.MethodGet && r.URL.Path == "/cpf/bulk/job-1":
			status := "processing"
			if atomic.AddInt32(&polls, 1) > 1 {
				status = "done"
			}
			writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{
				"id": "job-1", "status": status, "found": 1, "not_found": 1,
				"cpfs": []map[string]interface{}{{"cpf": "11144477735", "found": true, "name": "Ana"}},
			}})
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	job, err := c.BulkSubmit(context.Background(), []string{"111.444.777-35", "52998224725"}, &BulkOptions{FileName: "x.csv"})
	if err != nil || job.JobID != "job-1" {
		t.Fatalf("submit %+v %v", job, err)
	}
	s, err := c.BulkWait(context.Background(), job.JobID, time.Millisecond)
	if err != nil || s.Status != "done" || s.Found != 1 || *s.CPFs[0].Name != "Ana" {
		t.Fatalf("wait %+v %v", s, err)
	}
}

func TestBulkLimits(t *testing.T) {
	c := New("k")
	if _, err := c.BulkSubmit(context.Background(), nil, nil); err == nil {
		t.Fatal("empty accepted")
	}
	if _, err := c.BulkSubmit(context.Background(), make([]string, MaxBulkCPFs+1), nil); err == nil {
		t.Fatal("oversized accepted")
	}
}

func TestHelpers(t *testing.T) {
	if !IsValidCPF("529.982.247-25") || IsValidCPF("11111111111") || IsValidCPF("52998224724") {
		t.Fatal("IsValidCPF")
	}
	if d, _ := NormalizeBirthDate("1990-06-15"); d != "15/06/1990" {
		t.Fatal(d)
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	other, otherCalls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {})
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.BaseURL, http.StatusTemporaryRedirect)
	})
	_, err := c.Lookup(context.Background(), "12345678909")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("want APIError 307, got %v", err)
	}
	if atomic.LoadInt32(otherCalls) != 0 {
		t.Fatal("the redirect was followed")
	}
}

func TestNetworkErrorHidesCPF(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	for _, base := range []string{srv.URL, "http://bad host"} {
		_, err := New("test-key", WithBaseURL(base)).Lookup(context.Background(), "12345678909")
		if err == nil || strings.Contains(err.Error(), "12345678909") {
			t.Fatalf("unexpected error %v", err)
		}
	}
}

func TestLookupWithoutBirthDate(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]interface{}{
			"cpf": "12345678909", "name": "Fulano de Tal", "gender": nil, "birthDate": nil,
			"day": nil, "month": nil, "year": nil, "birthDateWarning": "birth_date_unavailable",
		}})
	})
	p, err := c.Lookup(context.Background(), "12345678909")
	if err != nil {
		t.Fatal(err)
	}
	if p.BirthDate != "" || p.Year != 0 || p.BirthDateWarning != "birth_date_unavailable" {
		t.Fatalf("unexpected %+v", p)
	}
}
