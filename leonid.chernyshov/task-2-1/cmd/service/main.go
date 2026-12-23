package main

import "fmt"

func processEmployee(lower, upper int) (int, int, bool) {
	var (
		operator    string
		temperature int
	)

	if _, err := fmt.Scan(&operator, &temperature); err != nil {
		fmt.Println("Reading temperature requirement: ", err)

		return lower, upper, false
	}

	switch operator {
	case ">=":
		if temperature > lower {
			lower = temperature
		}
	case "<=":
		if temperature < upper {
			upper = temperature
		}
	default:
		fmt.Println("Invalid operation")

		return lower, upper, false
	}

	return lower, upper, true
}

func processDepartment(employees int) {
	lower := 15
	upper := 30

	for range employees {
		var ok bool

		lower, upper, ok = processEmployee(lower, upper)
		if !ok {
			return
		}

		if lower > upper {
			fmt.Println(-1)
		} else {
			fmt.Println(lower)
		}
	}
}

func main() {
	var departments int

	if _, err := fmt.Scan(&departments); err != nil {
		fmt.Println("Reading departments count: ", err)

		return
	}

	if departments < 1 || departments > 1000 {
		fmt.Println("Invalid number of departments")

		return
	}

	for range departments {
		var employees int

		if _, err := fmt.Scan(&employees); err != nil {
			fmt.Println("Reading employees count: ", err)

			return
		}

		if employees < 1 || employees > 1000 {
			fmt.Println("Invalid number of employees")

			return
		}

		processDepartment(employees)
	}
}
