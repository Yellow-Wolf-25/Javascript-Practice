package cars

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(carsPerHour int, successRate float64) float64 {
	return float64(carsPerHour) * (successRate / 100.0)
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(carsPerHour int, successRate float64) int {
	return int(CalculateWorkingCarsPerHour(carsPerHour, successRate) / 60)
}

func CalculateCost(carsCount int) uint {
	groupsOfTen := carsCount / 10
	remainingCars := carsCount % 10
	return uint(groupsOfTen*95000 + remainingCars*10000)
}