package shorter

import (
	"context"
	"github.com/gorilla/mux"
	"html/template"
	"net/http"
	"net/url"
	"shoreter/internal/domain"
	"shoreter/internal/provider"
)

type Service struct {
	storage provider.StorageProvider
	ctx     context.Context
}

func NewService(storage provider.StorageProvider) *Service {
	return &Service{storage: storage}
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx = ctx
	return nil
}

func (s *Service) Stop() {
}

func isValidUrl(token string) bool {
	_, err := url.ParseRequestURI(token)
	if err != nil {
		return false
	}

	u, err := url.Parse(token)
	if err != nil || u.Host == "" {
		return false
	}

	return true
}

func (s *Service) IndexPage(w http.ResponseWriter, r *http.Request) {
	templ, _ := template.ParseFiles("templates/index.html")
	result := domain.Result{}

	if r.Method == "POST" {
		if !isValidUrl(r.FormValue("url")) {
			result.Status = "Ссылка имеет неправильный формат!"
			result.Url = ""
		} else {
			result.Url = r.FormValue("url")
			key, err := s.storage.Create(s.ctx, result.Url)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			result.Key = key
		}
	}
	_ = templ.Execute(w, result)
}

func (s *Service) RedirectTo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	url, err := s.storage.GetById(s.ctx, vars["key"])

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusMovedPermanently)
}
