package healthcheck

import (
	"company/ipcc/AAA/internal/domain/healthcheck"
)

func healthcheckService() any {
	return healthcheck.GetHealthCheck()
}
