package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader intercepts the status code before forwarding it.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the real writer with our custom one, pre-set to 200
		rw := &responseWriter{w, http.StatusOK}

		// Pass the wrapped writer to the next handler
		next.ServeHTTP(rw, r)

		// The handler has now finished. rw.statusCode holds the real status.
		log.Printf("%s %s %d %v",
			r.Method,
			r.URL.Path,
			rw.statusCode,
			time.Since(start),
		)
	})
}

type application struct {
	logger *slog.Logger
}

func (app *application) healthcheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "status: available\n")
	app.logger.Info("healthcheck handler called")
}

func (app *application) listBooks(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "list of books (coming soon)\n")
	app.logger.Info("listBooks handler called")
}

func (app *application) getBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "get book with id: %s\n", id)
	app.logger.Info("getBook handler called", "id", id)
}

func (app *application) createBook(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "book created (coming soon)\n")
	app.logger.Info("createBook handler called")
}

func (app *application) deleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.WriteHeader(http.StatusNoContent)
	app.logger.Info("deleteBook handler called", "id", id)
}

func main() {
	// Create structured logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Inject logger into application struct
	app := &application{
		logger: logger,
	}

	// Register routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthcheck", app.healthcheck)
	mux.HandleFunc("GET /v1/books", app.listBooks)
	mux.HandleFunc("GET /v1/books/{id}", app.getBook)
	mux.HandleFunc("POST /v1/books", app.createBook)
	mux.HandleFunc("DELETE /v1/books/{id}", app.deleteBook)

	// Startup log
	logger.Info("starting server", "addr", ":4000")

	// Wrap router with middleware
	err := http.ListenAndServe(":4000", loggingMiddleware(mux))
	log.Fatal(err)
}

//Check in Q1: If a handler calls w.Write([]byte("ok")) without calling w.WriteHeader() first, what status code does the 
// client receive? What will rw.statusCode hold if you pre-set it to http.StatusOK?
// ---> The client will receive a 200 ok status. If rw.statusCode = http.StatusOK, w.statusCode will hold 200.

//Check in Q2: The middleware is applied once in main, wrapping the entire router. If you have five handlers,
//how many times does each request pass through the middleware?
// ---> The middleware runs once per request.

//Check in Q3: Why is it better to pass the logger through a struct rather than declaring var logger = slog.New(...) at the top of the file?
// ---> Using a struct is best go practice, makes code look cleaner, and it avoids using go variables. 


//Check in Q4: Why does deleteBook not write a response body? What does HTTP 204 communicate to the client?
// ---> It does not write a responseBody because HTTP 204 does not return a body. It means the connection worked, but there is no body returned.


//For Test 6 you did not write a 404 handler. Where did the 404 come from? What status code does the middleware log, and what does 
//that confirm about your custom response writer?
// ---> 404 is automatic from go http.ServeMux when there is no matching route. It confirms wrapper works okay. 