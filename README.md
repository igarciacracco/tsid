# TSID for Go

**A fast, thread-safe Go library for generating TSIDs (Time-Sortable Identifiers). These K-Sortable, 64-bit IDs are perfect for use as database primary keys.**

This package provides a simple and efficient implementation of the TSID specification, making it easy to generate unique, time-sortable identifiers in your Go applications.

## Features

- High Performance: Generates millions of IDs per second with low overhead.
- Thread-Safe: Safe for concurrent use in goroutines.
- Database Friendly: Implements sql.Scanner and driver.Valuer for easy database integration.
- Standard Compliant: Follows the official TSID specification, including Crockford's Base32 encoding.
- Zero Dependencies: Lightweight and easy to integrate.

## Installation
To get started, use go get to add the package to your project.
```
go get github.com/igarciacracco/tsid
```

## Usage
Here is a simple example of how to generate a new TSID.
```
package main

import (
"fmt"
"log"

	"[github.com/](https://github.com/)<your-username>/tsid"
)

func main() {
// Generate a new TSID
id, err := tsid.New()
if err != nil {
log.Fatalf("Failed to generate TSID: %v", err)
}

	// Print its different representations
	fmt.Printf("String representation: %s\n", id.String()) // e.g., "01H8XGJWBWBAQ0JDB1W3E6S3T4"
	fmt.Printf("Integer representation: %d\n", id.Int64())  // e.g., 1435834228063013428
	fmt.Printf("Timestamp: %v\n", id.Time())               // e.g., 2023-08-29 10:00:00 +0000 UTC
}
```

## License
This project is licensed under the MIT License. See the LICENSE file for details.