// Package app wires the service together: clients, storage, routes, and the
// server's lifetime.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"kun-galgame-sticker-api/internal/infrastructure/database"
	"kun-galgame-sticker-api/internal/middleware"
	identityhandler "kun-galgame-sticker-api/internal/platform/identity/handler"
	"kun-galgame-sticker-api/internal/platform/identity/oauth"
	identityservice "kun-galgame-sticker-api/internal/platform/identity/service"
	stickerhandler "kun-galgame-sticker-api/internal/platform/sticker/handler"
	stickerrepo "kun-galgame-sticker-api/internal/platform/sticker/repository"
	stickerservice "kun-galgame-sticker-api/internal/platform/sticker/service"
	"kun-galgame-sticker-api/pkg/catalogclient"
	"kun-galgame-sticker-api/pkg/communityclient"
	"kun-galgame-sticker-api/pkg/config"
	"kun-galgame-sticker-api/pkg/imageclient"
	"kun-galgame-sticker-api/pkg/userclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// The read and write timeouts leave room for the two slow requests this
	// service has: a 10 MiB upload from a slow uplink, and a pack download
	// that spends up to a minute fetching images.
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 2 * time.Minute
	writeTimeout      = 3 * time.Minute
	// Longer than the 90 seconds Traefik keeps an idle upstream connection, so
	// the proxy is always the side that closes and never reuses a dead one.
	idleTimeout = 2 * time.Minute
	// Docker sends SIGKILL ten seconds after SIGTERM.
	shutdownTimeout = 8 * time.Second
)

type App struct {
	handler  http.Handler
	pool     *pgxpool.Pool
	stickers *stickerservice.Service
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	users := userclient.New(userclient.Config{
		BaseURL:      cfg.OAuth.ServerURL,
		ClientID:     cfg.OAuth.ClientID,
		ClientSecret: cfg.OAuth.ClientSecret,
		ImageCDNBase: cfg.Image.CDNBase,
	})
	auth := identityservice.New(oauth.NewClient(cfg.OAuth), users)
	session, err := middleware.NewSession(auth, cfg.OAuth.ClientSecret, cfg.Server.Secure)
	if err != nil {
		return nil, fmt.Errorf("session key: %w", err)
	}

	var images *imageclient.Client
	if cfg.Image.BaseURL != "" {
		images = imageclient.New(imageclient.Config{
			BaseURL:      cfg.Image.BaseURL,
			CDNBase:      cfg.Image.CDNBase,
			ClientID:     cfg.OAuth.ClientID,
			ClientSecret: cfg.OAuth.ClientSecret,
		})
	}

	// catalog is optional: with no key the pickers answer 503 and every page
	// falls back to the free-text game and character names already stored.
	catalog := catalogclient.New(catalogclient.Config{
		BaseURL: cfg.Catalog.BaseURL,
		APIKey:  cfg.Catalog.APIKey,
	})
	if !catalog.Configured() {
		slog.Warn("catalog not configured: game and character linking is disabled")
	}

	// Comments live in the infra community service. Unconfigured means a pack
	// page simply has no comment section.
	community := communityclient.New(communityclient.Config{
		BaseURL:      cfg.Community.BaseURL,
		ClientID:     cfg.OAuth.ClientID,
		ClientSecret: cfg.OAuth.ClientSecret,
	})
	if !community.Configured() {
		slog.Warn("community not configured: pack comments are disabled")
	}

	pool, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return nil, err
	}
	stickers := stickerservice.New(stickerrepo.New(pool), images, users, catalog, community)

	handler, err := newRouter(
		stickerhandler.New(stickers), identityhandler.New(auth, session), session, cfg.CORS,
	)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &App{handler: handler, pool: pool, stickers: stickers}, nil
}

// Serve answers requests until ctx is done, then drains the ones in flight.
func (a *App) Serve(ctx context.Context, addr string) error {
	a.stickers.StartRefPing(ctx)

	server := &http.Server{
		Addr:              addr,
		Handler:           a.handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "addr", addr)

	select {
	case err := <-failed:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	drain, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		// Closing the pool would wait on the very requests that did not finish.
		slog.Warn("shutdown cut requests off", "error", err)
		return nil
	}
	a.pool.Close()
	return nil
}
