package main

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go-demo/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
