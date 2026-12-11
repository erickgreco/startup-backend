package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/cmd/config"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/docsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/mailmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/http/handler"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/http/router"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/mailing"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/projdocs"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/leadsrep"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/quotesrep"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/usersrep"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/service/leadserv"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/service/quoteserv"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/service/userserv"
	"github.com/erickgreco/startup-backend/shared/logger"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// const version string = "0.0.1"

type Server struct {
	httpServer *http.Server
	db         *pgxpool.Pool
	cfg        *config.Config
}

func New(db *pgxpool.Pool, cfg *config.Config) *Server {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// nil disables proxy trust
	// Cannot fail: Gin returns nil for a nil/empty list; errors only occur with invalid CIDRs
	_ = r.SetTrustedProxies(nil)

	s := &Server{
		httpServer: nil,
		db:         db,
		cfg:        cfg,
	}

	router.Setup(r, s.buildHandlers())

	// ** http.Server propio en vez de r.Run(): Gin no expone Shutdown
	s.httpServer = &http.Server{
		Addr:              cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout,
	}

	return s
}

// Ensambla cada cadena repository -> service -> handler
// Cada capa se asigna a su tipo interfaz (domain.LeadRepository, domain.LeadService), nunca
// al struct concreto. Esto es lo unico que permite que handler y service dependan de
// abstracciones, no de implementaciones (Dependency Inversion)
func (s *Server) buildHandlers() *router.Handlers {
	var leadsRepo leadsmod.LeadRepository = leadsrep.NewLeadRepository(s.db)
	var leadsSrv leadsmod.LeadService = leadserv.NewLeadService(leadsRepo)
	leadsHandler := handler.NewLeadsHandler(leadsSrv)

	var quotesRepo quotesmod.QuoteRepository = quotesrep.NewQuotesRepository(s.db)
	var quotesRenderer docsmod.QuoteRenderer = projdocs.NewQuoteRenderer()
	var quoteMailer mailmod.QuoteMailer = mailing.NewQuoteMailer(s.cfg.ResendAPIKey)
	var quotesSrv quotesmod.QuoteService = quoteserv.NewQuoteService(quotesRepo, leadsRepo, quotesRenderer, quoteMailer)
	quotesHandler := handler.NewQuotesHandler(quotesSrv)

	var userProfileRepo usermod.UserProfileRepository = usersrep.NewUserProfileRepository(s.db)
	var userProfileServ usermod.UserProfileService = userserv.NewUserProfileService(userProfileRepo)
	userProfileHandler := handler.NewUserProfileHandler(userProfileServ)

	return &router.Handlers{
		Health:      handler.NewHealthHandler(),
		Leads:       leadsHandler,
		Quotes:      quotesHandler,
		UserProfile: userProfileHandler,
	}
}

// Run bloquea hasta que ctx se cancela (SIGINT/SIGTERM) o el servidor falla al arrancar.
// Al cancelarse deja de aceptar conexiones y espera a las peticiones en curso
// hasta ShutdownTimeout
func (s *Server) Run(ctx context.Context) error {
	// * Se abre el puerto antes de la goroutine: si esta ocupado el error regresa aqui mismo
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", s.cfg.Port)
	if err != nil {
		return fmt.Errorf("server: run: port %q: %w", s.cfg.Port, err)
	}

	serveErr := make(chan error, 1)

	go func() {
		// * ErrServerClosed es la salida normal despues de Shutdown, no es un error
		if err := s.httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	logger.Info("server_listening", "port", s.cfg.Port)

	select {
	case err := <-serveErr:
		return fmt.Errorf("server: serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("server_shutting_down", "timeout", s.cfg.ShutdownTimeout.String())

	// ! ctx ya esta cancelado; WithoutCancel conserva sus valores pero no la cancelacion,
	// ! si no, Shutdown terminaria al instante sin esperar a nadie
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.ShutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server: shutdown: %w", err)
	}

	logger.Info("server_stopped")

	return nil
}
