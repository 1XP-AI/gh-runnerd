package livecanary

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/actions/scaleset"
)

func newSDKCreateFixture(t *testing.T, response string) (*SDKAPI, *atomic.Int32) {
	t.Helper()
	a := approval()
	var creates atomic.Int32
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/actions/runners/registration-token"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"token":"fixture-registration"}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/actions/runner-registration"):
			claims, _ := json.Marshal(map[string]int64{"exp": time.Now().Add(time.Hour).Unix()})
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"url":"`+server.URL+`/tenant/","token":"eyJhbGciOiJub25lIn0.`+base64.RawURLEncoding.EncodeToString(claims)+`."}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/runnerscalesets"):
			creates.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, response)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	transport, ok := server.Client().Transport.(*http.Transport)
	if !ok {
		t.Fatal("TLS fixture transport is not an HTTP transport")
	}
	transport = transport.Clone()
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != server.Listener.Addr().String() {
			return nil, errors.New("non-fixture address denied")
		}
		return (&net.Dialer{Timeout: time.Second}).DialContext(ctx, network, address)
	}
	retry := &http.Client{Transport: withResponseBudget(transport), Timeout: 2 * time.Second}
	options := []scaleset.HTTPOption{
		scaleset.WithHTTPClient(retry),
		scaleset.WithRetry(scaleset.RetryConfig{Max: 0}),
		scaleset.WithLogger(slog.New(slog.DiscardHandler)),
	}
	client, err := scaleset.NewClientWithPersonalAccessToken(scaleset.NewClientWithPersonalAccessTokenConfig{
		GitHubConfigURL:     server.URL + "/fixture-org",
		PersonalAccessToken: "synthetic-installation-token",
	}, options...)
	if err != nil {
		t.Fatal("construct pinned Scale Set client")
	}
	a.ActionsHosts = append(a.ActionsHosts, server.Listener.Addr().String())
	api := &SDKAPI{
		client:      client,
		rest:        retry,
		baseURL:     server.URL + "/api/v3",
		approval:    a,
		credentials: credentials(a),
		options:     options,
		queueHosts:  append([]string(nil), a.ActionsHosts...),
	}
	return api, &creates
}

func TestSDKCreateScaleSetRejectsAmbiguousWireIdentity(t *testing.T) {
	a := approval()
	identity := `"name":"` + a.setName() + `","runnerGroupId":` + strconv.Itoa(a.RunnerGroupID) + `,"labels":[{"type":"System","name":"` + a.setName() + `"}],"RunnerSetting":{"disableUpdate":true}`
	for _, tc := range []struct {
		name     string
		identity string
		wantErr  bool
	}{
		{name: "exact", identity: `"id":7,` + identity},
		{name: "duplicate id", identity: `"id":7,"id":8,` + identity, wantErr: true},
		{name: "case-folded duplicate id", identity: `"id":7,"ID":8,` + identity, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api, creates := newSDKCreateFixture(t, "{"+tc.identity+"}")
			set, err := api.CreateScaleSet(context.Background(), &scaleset.RunnerScaleSet{
				Name:          a.setName(),
				RunnerGroupID: a.RunnerGroupID,
				Labels:        []scaleset.Label{{Name: a.setName(), Type: "System"}},
				RunnerSetting: scaleset.RunnerSetting{DisableUpdate: true},
			})
			if tc.wantErr {
				if set != nil || !errors.Is(err, ErrRemote) {
					t.Fatalf("ambiguous create response = (%+v, %v), want generic remote error", set, err)
				}
			} else if err != nil || set == nil || set.ID != 7 || set.Name != a.setName() || set.RunnerGroupID != a.RunnerGroupID {
				t.Fatalf("exact create response = (%+v, %v), want approved identity", set, err)
			}
			if creates.Load() != 1 {
				t.Fatalf("create requests = %d, want exactly one", creates.Load())
			}
		})
	}
}
