package server

import (
	v1 "auth/api/helloworld/v1"
	"auth/internal/conf"
	"auth/internal/service"
	"os"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
)

const (
	key    = "randomString"
	MaxAge = 86400 * 30
	IsProd = false
)

// func getAuthCallbackFunction(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *http.Server {
// 	user, err := gothic.CompleteUserAuth(c.Http.)
// }

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *http.Server {
	store := sessions.NewCookieStore([]byte(key))
	gothic.Store = store
	googleClientId := os.Getenv("163370877941-5mb6bndj83j2p9o5ggigbognfk0of4ka.apps.googleusercontent.com")
	googleClientSecret := os.Getenv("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")
	goth.UseProviders(
		google.New(googleClientId, googleClientSecret, "http://localhost:3000/auth/google/callback"),
	)
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	// auth google
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// googleClientId := os.Getenv("163370877941-5mb6bndj83j2p9o5ggigbognfk0of4ka.apps.googleusercontent.com")
	// googleClientSecret := os.Getenv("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")

	// store := sessions.NewCookieStore([]byte(key))
	// store.MaxAge(MaxAge)

	// store.Options.Path = "/"
	// store.Options.HttpOnly = true
	// store.Options.Secure = IsProd

	// gothic.Store = store

	// goth.UseProviders(
	// 	google.New(googleClientId, googleClientSecret, "http://localhost:3000/auth/google/callback"),
	// )
	srv := http.NewServer(
		http.Address(c.Http.Addr),
		http.Middleware(
			logging.Server(logger),
			tracing.Server(),
		),
	)
	v1.RegisterGreeterHTTPServer(srv, greeter)
	// handler := NewAuthhandler(authSvc)
	authHandler := &AuthHandler{}
	r := srv.Route("/")
	r.GET("/auth/{provider}", authHandler.beginAuth)
	r.GET("/auth/{provider}/callback", authHandler.getAuthCallbackFunction)
	return srv
}
