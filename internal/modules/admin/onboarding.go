package admin

import (
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

const (
	onboardingStepProfile   = "profile"
	onboardingStepTables    = "tables"
	onboardingStepMenu      = "menu"
	onboardingStepCompleted = "completed"
)

func advanceOnboardingAfterTableAdd(restaurantId string, currentStep string) {
	if currentStep == onboardingStepCompleted {
		return
	}
	if currentStep == onboardingStepProfile {
		repository.UpdateOnboardingStep(restaurantId, onboardingStepTables)
	}
}

func canAddMenuItem(currentStep string) bool {
	return currentStep == onboardingStepTables ||
		currentStep == onboardingStepMenu ||
		currentStep == onboardingStepCompleted
}

func advanceOnboardingAfterMenuAdd(restaurantId string, currentStep string) {
	if currentStep == onboardingStepCompleted {
		return
	}
	if currentStep == onboardingStepTables {
		repository.UpdateOnboardingStep(restaurantId, onboardingStepMenu)
		currentStep = onboardingStepMenu
	}
	if currentStep == onboardingStepMenu {
		categoryCount := repository.CountCategoriesByRestaurantId(restaurantId)
		dishCount := repository.CountDishesByRestaurantId(restaurantId)
		if categoryCount >= 1 && dishCount >= 1 {
			repository.UpdateOnboardingStep(restaurantId, onboardingStepCompleted)
		}
	}
}

func onboardingBlockedResponse(message string) response.Response {
	return response.Response{
		Success:    false,
		Message:    message,
		StatusCode: "ERR_ONBOARDING",
	}
}
