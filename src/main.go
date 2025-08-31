package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"employee_api/src/config"
	"employee_api/src/runtime"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		runtime.Module,
		fx.Invoke(func(appCfg config.AppConfig, router *gin.Engine) {
			if appCfg.Mode == "lambda" {
				return
			}
			log.Printf("listening on %s", appCfg.HTTPAddr)
			if err := http.ListenAndServe(appCfg.HTTPAddr, router); err != nil { panic(err) }
		}),
	).Run()
}