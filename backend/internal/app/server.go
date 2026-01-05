package app

import "net/http"

type Server struct {
	addr string
	mux  *http.ServeMux
}

func New(addr string) *Server {
	mux := http.NewServeMux()

	// health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	return &Server{
		addr: addr,
		mux:  mux,
	}
}

func (s *Server) Start() error {
	return http.ListenAndServe(s.addr, s.mux)
}
