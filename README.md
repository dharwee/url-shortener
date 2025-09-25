### URL SHORTENER 
Will build this in stages:

1. A basic web server.

2. A data structure to store our URLs.

3. The logic to handle shortening new URLs.

4. The logic to handle redirecting short URLs.

### Core Concepts & Logic 💡
This project, while simple, utilizes several core concepts of the Go programming language and its standard library.

1. net/http Web Server
The application is built using Go's powerful standard library net/http package.

http.ListenAndServe(":8080", nil): This function starts an HTTP server that listens for incoming TCP connections on port 8080.

http.HandleFunc("/", urlHandler): This function registers a handler function (urlHandler) to process all requests for the root URL path (/).

2. Request Routing by Method
A single handler function, urlHandler, manages all requests. It uses a switch statement on the request method (r.Method) to decide what action to perform:

http.MethodGet: Handles the redirection logic for short URLs.

http.MethodPost: Handles the creation of new short URLs.

default: Rejects any other HTTP method (e.g., PUT, DELETE) with a 405 Method Not Allowed error.

3. Concurrency-Safe Data Store
Since a web server handles many requests at once, the data store must be protected from simultaneous access, which could corrupt the data (a "race condition").

URLStore Struct: A struct is used to hold the map of URLs and a sync.RWMutex. A mutex (mutual exclusion lock) ensures that only one goroutine can access the data at a time.

sync.RWMutex: A Read/Write mutex is used for performance.

mu.Lock(): An exclusive write lock. Used in the Put method. When one request is writing to the map, all other reads and writes are blocked.

mu.RLock(): A shared read lock. Used in the Get method. This allows any number of requests to read from the map at the same time, as long as no one is writing.

defer mu.Unlock(): The defer keyword ensures that the mutex is always unlocked when the function finishes, preventing deadlocks.

4. HTTP Redirects
When a GET request is made to a valid short URL, the server responds with an HTTP redirect.

http.Redirect(w, r, longURL, http.StatusFound): This function sends a 302 Found status code back to the client, along with a Location header containing the original long URL. The client's browser automatically reads this header and navigates to the new location.

### Future Improvements
Database Persistence: The current in-memory storage is volatile. The next step would be to replace the map with a database like SQLite, Redis, or PostgreSQL to make the shortened URLs permanent.

Randomized Short IDs: The current numeric IDs (1, 2, 3) are predictable. A better approach would be to generate a short, random, alphanumeric string for each ID.

Web Frontend: Create a simple HTML page with a form that allows users to submit URLs directly from the browser instead of using curl.
