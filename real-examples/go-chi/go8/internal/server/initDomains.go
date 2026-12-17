package server

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"

	"codeberg.org/gmhafiz/go8/internal/domain/authentication"
	authorHandler "codeberg.org/gmhafiz/go8/internal/domain/author/handler"
	authorRepo "codeberg.org/gmhafiz/go8/internal/domain/author/repository"
	authorUseCase "codeberg.org/gmhafiz/go8/internal/domain/author/usecase"
	bookHandler "codeberg.org/gmhafiz/go8/internal/domain/book/handler"
	bookRepo "codeberg.org/gmhafiz/go8/internal/domain/book/repository"
	bookUseCase "codeberg.org/gmhafiz/go8/internal/domain/book/usecase"
	"codeberg.org/gmhafiz/go8/internal/domain/health"
	"codeberg.org/gmhafiz/go8/internal/middleware"
	"codeberg.org/gmhafiz/go8/internal/utility/respond"
	"codeberg.org/gmhafiz/go8/third_party/memorystore"
	"github.com/gmhafiz/scs/v2"
)

func (s *Server) InitDomains() {
	s.initVersion()
	s.initSwagger()
	s.initMock()
	s.initAuthentication()
	s.initAuthor()
	s.initHealth()
	s.initBook()
}

func (s *Server) initVersion() {
	s.router.Route("/version", func(router chi.Router) {
		router.Use(middleware.JSON)

		router.Get("/", func(w http.ResponseWriter, r *http.Request) {
			respond.JSON(w, http.StatusOK, map[string]string{"version": s.Version})
		})
	})
}

func (s *Server) initHealth() {
	newHealthRepo := health.NewRepo()
	newHealthUseCase := health.New(newHealthRepo)
	health.RegisterHTTPEndPoints(s.router, newHealthUseCase)
}

//go:embed docs/*
var swaggerDocsAssetPath embed.FS

func (s *Server) initSwagger() {
	if s.Config().API.RunSwagger {
		docsPath, err := fs.Sub(swaggerDocsAssetPath, "docs")
		if err != nil {
			panic(err)
		}

		fileServer := http.FileServer(http.FS(docsPath))

		s.router.HandleFunc("/swagger", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
		})
		s.router.Handle("/swagger/", http.StripPrefix("/swagger", middleware.ContentType(fileServer)))
		s.router.Handle("/swagger/*", http.StripPrefix("/swagger", middleware.ContentType(fileServer)))
	}
}

func (s *Server) initBook() {
	newBookRepo := bookRepo.New(nil)
	newBookUseCase := bookUseCase.New(newBookRepo)
	bookHandler.RegisterHTTPEndPoints(s.router, s.validator, newBookUseCase)
}

func (s *Server) initAuthor() {
	newAuthorRepo := authorRepo.New(nil)
	newLRUCache := authorRepo.NewLRUCache(newAuthorRepo)
	newRedisCache := authorRepo.NewRedisCache(newAuthorRepo)
	newAuthorSearchRepo := authorRepo.NewSearch(nil)

	newAuthorUseCase := authorUseCase.New(
		s.cfg.Cache,
		newAuthorRepo,
		newAuthorSearchRepo,
		newLRUCache,
		newRedisCache,
	)
	authorHandler.RegisterHTTPEndPoints(s.router, s.validator, newAuthorUseCase)
}

func (s *Server) initAuthentication() {
	if s.session == nil {
		manager := scs.New()
		store := memorystore.New()
		manager.Store = store
		manager.CtxStore = store
		s.session = manager
	}
	repo := authentication.NewRepo(nil, nil, s.session)
	authentication.RegisterHTTPEndPoints(s.router, s.session, repo)
}
