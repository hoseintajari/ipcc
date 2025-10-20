package healthcheck

import "company/ipcc/ticketing/internal/domain/healthcheck"

func healthcheckService() any {
	return healthcheck.GetHealthCheck()
}
