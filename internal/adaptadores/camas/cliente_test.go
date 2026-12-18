package camas

import (
	"context"
	"net/http"
	"net/http/httptest"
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
}

func TestFake_idemKey(t *testing.T) {
	f := &Fake{Box: "BOX-1"}
	_, _ = f.Asignar(context.Background(), "PAC-1", "k1")
	if f.LastKey != "k1" || f.Calls != 1 {
		t.Fatalf("calls=%d key=%s", f.Calls, f.LastKey)
	}
}
