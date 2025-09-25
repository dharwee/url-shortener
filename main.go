package main

import(
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)
type URLStore struct{
	urls map[string]string //a map of shortID->longURL; it is basically in-memory database;
	// map : keys - short IDs, values- original long URLs
//------------
	mu sync.RWMutex //a read/write mutext to protect access
	//In Go, if multiple goroutines access a map at the same time (one writing, one reading), it can crash with a concurrent
	//map read nd mao write error. To prevent that, u wrap map access with mutex (mutual exclusion lock)
	//sync.RWMutex allows:
	//RLock-> multiple readers can safely access at once
	//Lock->only one writer at a time, and it blocks readers unitl its done
	//This way, URL store is goroutine-safe
//----------------
	id int //a simple couunter for generating IDs
}

//Get looks up a longURL for a given shortID
func(s *URLStore) Get(shortID string)(string,bool){
	s.mu.RLock()
//---
	//RUnlock() → must be called once for every RLock().
	//It prevents deadlocks and makes your function reliable even if you add early returns or errors later.
	//Go schedules s.mu.RUnlock() to run when the 
	//function ends, no matter how it ends (normal return, early return, even a panic).
	defer s.mu.RUnlock()
//---
	url,found :=s.urls[shortID]
	return url, found
}

//Put saves a new longURL nd returns the shortID for it
func(s *URLStore) Put(url string)string{
	s.mu.Lock()//Lock for writing
	defer s.mu.Unlock()
	s.id++
	shortID:=strconv.Itoa(s.id) //Convert integer ID to string
	s.urls[shortID]=url
	return shortID
}
//NewURLStore creates and returns a new URLStore
func NewURLStore() *URLStore{
	return &URLStore{
		urls: make(map[string]string),
		id: 0,
	}
}

//Global store for out application
var store=NewURLStore()

func urlHandler(w http.ResponseWriter, r *http.Request){
	switch r.Method{
	case http.MethodGet:
		//Handle redirection
		//The path will be "/<shortID>" so we trim the leading "/"
		shortID := strings.TrimPrefix(r.URL.Path,"/")
		longURL, found := store.Get(shortID)
		if !found{
			//If not found, send a 404 Not found error
			http.NotFound(w,r)
			return
		}
		//If found, redirect the user to the long URL
		http.Redirect(w,r,longURL,http.StatusFound)
	
	case http.MethodPost:
		//Handle URL shortening
		bodyBytes,err := io.ReadAll(r.Body)
		if err !=nil{
			http.Error(w,"Invalid request body",http.StatusBadRequest)
			return
		}
		longURL:=string(bodyBytes)
		shortID:=store.Put(longURL)
		//Construct the full short URL to return to the user
		shortURL := fmt.Sprintf("http://localhost:8080/%s",shortID)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w,shortURL)
//Example Flow

// User sends a POST request with body: https://golang.org

// Server reads the body → "https://golang.org"

// Calls store.Put → shortID = "1"

// Constructs full short URL → "http://localhost:8080/1"

// Responds with 201 Created and the short URL
	
	default:
		//Handle other methods like PUT, DELETE, etc
		http.Error(w,"Method not allowed", http.StatusMethodNotAllowed)
	
	}



}

//w http.ResponseWriter → lets you write a response
// back to the client (like sending HTML, JSON, etc.).

//r *http.Request → represents the incoming HTTP request
// (URL, headers, body, etc.)


func main(){
	//tell the http package to handle all requests to "/" with helloHandler
	http.HandleFunc("/",urlHandler)

	fmt.Println("Starting URL Shortener server on port 8080...")
	//Start a server listening on port 8080
	//If ListenAndServe returns an error, we log it and exit
	if err:=http.ListenAndServe(":8080",nil); err!=nil{
		fmt.Printf("Error starting server: %s\n", err)
	}

	// in Go : If the function succeeds → it returns nil as the error.
	//If it fails → it returns a non-nil error object describing what went wrong.
}



