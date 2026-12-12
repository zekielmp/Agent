package main

import (
	"encoding/json"
	"net/http"
)

type HandlerFunc func(w http.ResponseWriter, r *http.Request)

func (h HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h(w, r)
}

func (app *Application) routes() *http.ServeMux {
	mux := http.NewServeMux()
	
	mux.HandleFunc("GET /ping", app.healthCheck)
	mux.HandleFunc("POST /user/signup", app.handlers.SignUp)
	mux.HandleFunc("POST /user/signin", app.handlers.SignIn)
	mux.HandleFunc("POST /property/", app.handlers.AddProperty)
	mux.HandleFunc("GET /property/", app.handlers.GetProperties)
	mux.HandleFunc("GET /property/:id", app.handlers.GetProperty)
	mux.HandleFunc("POST /property/:id", app.handlers.UpdateProperty)

	return mux
}

func (app *Application) healthCheck(w http.ResponseWriter, r *http.Request) {

	res := map[string]string{
		"Author":     "Giwa Ezekiel",
		"Github_url": "https://github.com/zekielmp",
		"Message":    "Server is live...🤧",
	}

	w.WriteHeader(http.StatusOK)
	data, _ := json.MarshalIndent(res, "", "\t")
	_, err := w.Write(data)
	if err != nil {
		http.Error(w, "An error occurred, please try again", http.StatusBadRequest)
		return
	}

}
