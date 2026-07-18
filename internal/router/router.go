// Package router wires every service's HTTP handlers onto a single Gin
// engine under /api/v1, with auth and CORS middleware applied.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/auth"
	"snips-backend/internal/comment"
	"snips-backend/internal/config"
	"snips-backend/internal/feed"
	"snips-backend/internal/firebasepkg"
	"snips-backend/internal/follow"
	"snips-backend/internal/like"
	"snips-backend/internal/middleware"
	"snips-backend/internal/post"
	"snips-backend/internal/user"
)

// New builds the fully-wired Gin engine for the server.
func New(cfg config.Config, clients *firebasepkg.Clients) *gin.Engine {
	userRepo := user.NewRepository(clients.Firestore)
	userSvc := user.NewService(userRepo)

	postRepo := post.NewRepository(clients.Firestore)
	postSvc := post.NewService(postRepo, userSvc, clients.Firestore, cfg.FirebaseStorageBucket)

	likeRepo := like.NewRepository(clients.Firestore, postRepo)
	likeSvc := like.NewService(likeRepo)

	followRepo := follow.NewRepository(clients.Firestore)
	followSvc := follow.NewService(followRepo, userSvc)

	commentRepo := comment.NewRepository(clients.Firestore, postRepo)
	commentSvc := comment.NewService(commentRepo, userSvc)

	feedSvc := feed.NewService(postSvc, followSvc)
	authSvc := auth.NewService(userSvc)

	userHandler := user.NewHandler(userSvc, followSvc)
	postHandler := post.NewHandler(postSvc, userSvc, likeSvc)
	likeHandler := like.NewHandler(likeSvc)
	followHandler := follow.NewHandler(followSvc, userSvc)
	commentHandler := comment.NewHandler(commentSvc)
	feedHandler := feed.NewHandler(feedSvc, likeSvc)
	authHandler := auth.NewHandler(authSvc)

	// Always run in release mode regardless of the GIN_MODE env var — debug
	// mode is noisier and not something we want to depend on remembering to
	// set correctly in every deployment environment.
	gin.SetMode(gin.ReleaseMode)

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())
	engine.Use(middleware.MaxBodyBytes(1 << 20)) // 1 MiB request body cap
	engine.Use(middleware.CORS(cfg.AllowedOrigins))
	engine.Use(middleware.RateLimit(5, 20)) // 5 req/s sustained, burst 20, per client IP

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")
	api.Use(middleware.RequireAuth(clients.Auth))

	authHandler.Register(api)
	userHandler.Register(api)
	postHandler.Register(api)
	likeHandler.Register(api)
	followHandler.Register(api)
	commentHandler.Register(api)
	feedHandler.Register(api)

	return engine
}
