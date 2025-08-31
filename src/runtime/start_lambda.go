package runtime

import (
	"context"
	"github.com/gin-gonic/gin"
	ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
	"github.com/aws/aws-lambda-go/lambda"
	"go.uber.org/fx"
)

func StartLambda(lc fx.Lifecycle, r *gin.Engine) {
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		adapter := ginadapter.NewALB(r)
		go lambda.Start(adapter.ProxyWithContext)
		return nil
	}})
}