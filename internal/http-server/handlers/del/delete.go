package del

import (
	"log/slog"
	"net/http"
	"url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/storage"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type URLDel interface{
	DeleteURL(alias string) error
}

func New(log *slog.Logger, UrlDel URLDel) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.delete.New"
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)
		alias := chi.URLParam(r, "alias")
		if alias == ""{
			log.Info("alias is empty")
			render.JSON(w, r, response.Error("alias is required"))
			return
		}
		err := UrlDel.DeleteURL(alias)
		if err != nil{
			if err == storage.ErrURLNotFound{
				log.Info("url with this alias not found", slog.String("alias", alias))
				render.JSON(w, r, response.Error("URL not found"))
				return
			}
			log.Error("failed to delete url", sl.Err(err))
			render.JSON(w, r, response.Error("internal server"))
			return
		}
		log.Info("url deleted")
		render.JSON(w, r, response.OK())
	}
}