package outlet

import "restro-pos/internal/core/response"

func JobStatus(result response.Response) int {
	switch result.StatusCode {
	case "POOL_CLOSED", "POOL_NOT_INIT":
		return 503
	case "CONTEXT_CLOSED":
		return 504
	case "TASK_PANIC":
		return 500
	}
	return 400
}
