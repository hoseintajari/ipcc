package healthcheck

import "company/ipcc/contactCenter/internal/domain/healthcheck"

func healthcheckService() any {
	return healthcheck.GetHealthCheck()
}
