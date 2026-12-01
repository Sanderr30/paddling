package app

import (
	"net/http"
	"os"

	imagesadapter "github.com/Sanderr30/paddling/backend/internal/adapter/images"
	authcontroller "github.com/Sanderr30/paddling/backend/internal/controller/auth"
	"github.com/Sanderr30/paddling/backend/internal/controller/frontend"
	imagescontroller "github.com/Sanderr30/paddling/backend/internal/controller/images"
	newscontroller "github.com/Sanderr30/paddling/backend/internal/controller/news"
	sourcescontroller "github.com/Sanderr30/paddling/backend/internal/controller/sources"
	authrepo "github.com/Sanderr30/paddling/backend/internal/repository/auth"
	newsrepo "github.com/Sanderr30/paddling/backend/internal/repository/news"
	sourcesrepo "github.com/Sanderr30/paddling/backend/internal/repository/sources"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
	authusecase "github.com/Sanderr30/paddling/backend/internal/usecase/auth"
	imagesusecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
	sourcesusecase "github.com/Sanderr30/paddling/backend/internal/usecase/sources"
)

func newAuth(queries *sqlc.Queries, apiKey, jwtSecret string) (*authusecase.Service, error) {
	return authusecase.New(authrepo.New(queries), apiKey, jwtSecret)
}

func newHandler(queries *sqlc.Queries, access *authusecase.Service, static *os.Root) http.Handler {
	auth := authcontroller.New(access)
	news := newsusecase.New(newsrepo.New(queries))
	sourceRepo := sourcesrepo.New(queries)
	sources := sourcesusecase.New(sourceRepo)
	images := imagesusecase.New(sourceRepo.ListBaseURLs, imagesadapter.New())

	api := http.NewServeMux()
	api.HandleFunc("POST /api/auth/login", auth.Login)
	newscontroller.Register(api, news, auth.Admin, auth.Service)
	sourcescontroller.Register(api, sources, auth.Admin)
	imagescontroller.Register(api, images)

	root := http.NewServeMux()
	root.Handle("/api/", api)
	root.Handle("/api", api)
	root.Handle("/", frontend.Handler(static))
	return root
}
