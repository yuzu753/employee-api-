package runtime

import (
	"employee_api/src/config"
	"employee_api/src/domain"
	"employee_api/src/infrastructure/datasource"
	"employee_api/src/infrastructure/log"
	"employee_api/src/infrastructure/repository"
	"employee_api/src/interface/web"
	"employee_api/src/interface/web/controller"
	"employee_api/src/interface/web/middleware"
	"employee_api/src/usecase"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		config.LoadAppConfig,
		config.LoadDBConfig,
		logx.NewLogger,
		datasource.NewPgPool,
		fx.Annotate(
			repository.NewEmployeePg,
			fx.As(new(domain.EmployeeRepository)),
		),
		usecase.NewEmployeeCreateUsecase,
		usecase.NewEmployeeGetUsecase,
		usecase.NewEmployeeUpdateUsecase,
		usecase.NewEmployeeDeleteUsecase,
		usecase.NewEmployeeSearchUsecase,
		middleware.NewLoggingMiddleware,
		middleware.NewMaskingMiddleware,
		controller.NewHealthController,
		controller.NewEmployeeController,
		web.NewRouter,
	),
)