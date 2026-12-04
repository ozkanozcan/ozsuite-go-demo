package main

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
