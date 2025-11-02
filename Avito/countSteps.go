package Avito

import (
	"fmt"
	"reflect"
)

// Условие задачи
// Мы в Авито любим проводить соревнования, — недавно мы устроили
// чемпионат по шагам. И вот настало время подводить итоги!

// Необходимо определить userIds участников, которые прошли
// наибольшее количество шагов steps за все дни, не пропустив
// ни одного дня соревнований.

// Пример
// # Пример 1
// # ВВОД
// statistics = [
//     [{ userId: 1, steps: 1000 }, { userId: 2, steps: 1500 }],
//     [{ userId: 2, steps: 1000 }]
// ]

// # ВЫВОД
// champions = { userIds: [2], steps: 2500 }

// # Пример 2
// statistics = [
//     [{ userId: 1, steps: 2000 }, { userId: 2, steps: 1500 }],
//     [{ userId: 2, steps: 4000 }, { userId: 1, steps: 3500 }]
// ]

// # ВЫВОД
// champions = { userIds: [1, 2], steps: 5500 }

type Statistic struct {
	UserID int
	Steps  int
}

type Result struct {
	UserIDs []int
	Steps   int
}

func main() {
	fmt.Println("example 1", reflect.DeepEqual(
		getChampions(
			[][]Statistic{
				{{UserID: 1, Steps: 2000}, {UserID: 2, Steps: 1500}},
				{{UserID: 2, Steps: 1000}},
			},
		),
		Result{
			UserIDs: []int{2},
			Steps:   2500,
		},
	))

	fmt.Println("example 2", reflect.DeepEqual(
		getChampions(
			[][]Statistic{
				{{UserID: 1, Steps: 2000}, {UserID: 2, Steps: 1500}},
				{{UserID: 2, Steps: 4000}, {UserID: 1, Steps: 3500}},
			},
		),
		Result{
			UserIDs: []int{1, 2},
			Steps:   5500,
		},
	))
}

// Решение
func getChampions(statistics [][]Statistic) Result {
	totalSteps := make(map[int]int)
	userDays := make(map[int]map[int]bool)

	for dayIndex, dayStats := range statistics {
		for _, stat := range dayStats {
			totalSteps[stat.UserID] += stat.Steps

			if userDays[stat.UserID] == nil {
				userDays[stat.UserID] = make(map[int]bool)
			}
			userDays[stat.UserID][dayIndex] = true
		}
	}

	totalDays := len(statistics)
	maxSteps := 0
	var champions []int

	for userID, steps := range totalSteps {
		if len(userDays[userID]) == totalDays {
			if steps > maxSteps {
				maxSteps = steps
				champions = []int{userID}
			} else if steps == maxSteps {
				champions = append(champions, userID)
			}
		}
	}

	return Result{UserIDs: champions, Steps: maxSteps}
}
