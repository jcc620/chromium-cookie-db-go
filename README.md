# Chromium Cookies DB Go

## About

Chromium stores cookies in a SQLite database file. This package was created to allow writing to that database programatically on Linux systems. It allows only very basic interactions, deleting a cookie based on host and cookie name and creating a cookie, with a given host, name, value and TTL. It should be noted that writing to this database while Chromium is running is unsafe and the changes may be overwritten by the running Chromium process.

## Usage

The package can be used as follows:

```go
package main

import (
    ccdb "github.com/jcc620/chromium-cookie-db-go"
)

func main() {
    // Connect to the cookie DB for the default chromium profile
    conn, err := ccdb.ConnectToDB("Default")
    if err != nil {
        panic(err)
    }
    defer conn.Close()

    // Delete the exampleCookie, if it exists
    if err := conn.DeleteCookie("example.com", "exampleCookie"); err != nil {
        panic(err)
    }
    // Set a new exampleCookie which will epire in 1 year
    if err := conn.AddCookie("example.com", "exampleCookie", "exampleValue", 365) err != nil {
        panic(err)
    }
}
```

## Credit

* https://n8henrie.com/2014/05/decrypt-chrome-cookies-with-python/