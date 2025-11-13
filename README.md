# morehttp: HTTP utilities for Go

## Getting started

```sh
go get -u github.com/securehaven/morehttp
```

## Server

A wrapper for the standard http.Server that implements a graceful shutdown.

```go
server := NewServer(&http.Server{
	Addr: ":8000"
})

handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome!")
})

if err := server.ListenAndServe(handler); err != nil {
	log.Fatal(err)
}
```
