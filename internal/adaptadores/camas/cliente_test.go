package camas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCliente_asignarOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/asignar" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paciente_id":"PAC-1","box":"BOX-9"}`))
	}))
	defer srv.Close()

	c := NewCliente(srv.URL)
	c.HTTPClient.Timeout = time.Second
	out, err := c.Asignar(context.Background(), "PAC-1", "idem-PAC-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.Box != "BOX-9" {
		t.Fatalf("box=%s", out.Box)
	}
	if c.RetriesTotal.Load() != 0 || c.RetriesFail.Load() != 0 {
		t.Fatalf("retries unexpected total=%d fail=%d", c.RetriesTotal.Load(), c.RetriesFail.Load())
	}
}

func TestCliente_timeoutReintentaYFalla(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paciente_id":"PAC-1","box":"BOX-9"}`))
	}))
	defer srv.Close()

	c := NewCliente(srv.URL)
	c.HTTPClient.Timeout = 20 * time.Millisecond
	_, err := c.Asignar(context.Background(), "PAC-1", "idem-PAC-1")
	if err == nil {
		t.Fatal("expected timeout after retries")
	}
	if c.RetriesTotal.Load() != int64(MaxReintentos) {
		t.Fatalf("RetriesTotal=%d want %d", c.RetriesTotal.Load(), MaxReintentos)
	}
	if c.RetriesFail.Load() != 1 {
		t.Fatalf("RetriesFail=%d want 1 (este intento, no histórico)", c.RetriesFail.Load())
	}
	if c.RetriesOK.Load() != 0 {
		t.Fatalf("RetriesOK=%d", c.RetriesOK.Load())
	}
}

func TestCliente_503luegoOK_mismaClave(t *testing.T) {
	var n atomic.Int32
	var mu sync.Mutex
	var claves []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req asignarReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		claves = append(claves, req.Clave)
		mu.Unlock()
		if n.Add(1) <= 2 {
			http.Error(w, `{"error":"servicio temporalmente no disponible"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paciente_id":"PAC-1","box":"BOX-OK"}`))
	}))
	defer srv.Close()

	c := NewCliente(srv.URL)
	c.HTTPClient.Timeout = time.Second
	out, err := c.Asignar(context.Background(), "PAC-1", "idem-PAC-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.Box != "BOX-OK" {
		t.Fatalf("box=%s", out.Box)
	}
	if c.RetriesTotal.Load() != 2 || c.RetriesOK.Load() != 1 || c.RetriesFail.Load() != 0 {
		t.Fatalf("total=%d ok=%d fail=%d", c.RetriesTotal.Load(), c.RetriesOK.Load(), c.RetriesFail.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(claves) != 3 {
		t.Fatalf("calls=%d want 3", len(claves))
	}
	for _, k := range claves {
		if k != "idem-PAC-1" {
			t.Fatalf("clave=%s", k)
		}
	}
}

func TestCliente_RetriesFailNoHistorico(t *testing.T) {
	// Primera llamada: éxito con reintentos → RetriesOK++.
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			http.Error(w, "fail", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paciente_id":"PAC-1","box":"BOX-1"}`))
	}))
	defer srv.Close()

	c := NewCliente(srv.URL)
	c.HTTPClient.Timeout = time.Second
	if _, err := c.Asignar(context.Background(), "PAC-1", "k1"); err != nil {
		t.Fatal(err)
	}
	if c.RetriesFail.Load() != 0 || c.RetriesOK.Load() != 1 {
		t.Fatalf("after OK: fail=%d ok=%d", c.RetriesFail.Load(), c.RetriesOK.Load())
	}

	// Segunda llamada: fallo en el primer intento (sin reintentos útiles si... always fail all).
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "fail", http.StatusServiceUnavailable)
	}))
	defer srv2.Close()
	c.BaseURL = srv2.URL
	if _, err := c.Asignar(context.Background(), "PAC-2", "k2"); err == nil {
		t.Fatal("expected fail")
	}
	// Debe incrementar Fail una vez por esta llamada (retried), no por el histórico de RetriesTotal.
	if c.RetriesFail.Load() != 1 {
		t.Fatalf("RetriesFail=%d want 1", c.RetriesFail.Load())
	}
}

func TestFake_idemKey(t *testing.T) {
	f := &Fake{Box: "BOX-1"}
	_, _ = f.Asignar(context.Background(), "PAC-1", "k1")
	if f.LastKey != "k1" || f.Calls != 1 {
		t.Fatalf("calls=%d key=%s", f.Calls, f.LastKey)
	}
}
