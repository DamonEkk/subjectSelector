package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

const saveFile = "subjects.json"

//
// ─────────────────────────────────────────────
// DATA MODELS
// ─────────────────────────────────────────────
//

type Prereq struct {
	Name    string
	SameSem bool
}

type Subject struct {
	Name          string
	Semester      int // 0 = both, 1 = sem1, 2 = sem2
	Prerequisites []Prereq
}

type SemesterPlan struct {
	Year    int
	Sem     int
	Courses []string
}

//
// ─────────────────────────────────────────────
// GLOBAL STATE
// ─────────────────────────────────────────────
//

var subjects []Subject

//
// ─────────────────────────────────────────────
// SAVE / LOAD
// ─────────────────────────────────────────────
//

func save() {
	data, _ := json.MarshalIndent(subjects, "", "  ")
	_ = os.WriteFile(saveFile, data, 0644)
}

func load() {
	data, err := os.ReadFile(saveFile)
	if err == nil {
		_ = json.Unmarshal(data, &subjects)
	}
}

func cleanData() {
	seen := make(map[string]bool)
	var cleaned []Subject

	for _, s := range subjects {
		if s.Name == "" {
			continue
		}
		if seen[s.Name] {
			continue
		}
		seen[s.Name] = true

		if s.Semester < 0 || s.Semester > 2 {
			s.Semester = 0
		}

		cleaned = append(cleaned, s)
	}

	subjects = cleaned
}

//
// ─────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────
//

func semLabel(n int) string {
	switch n {
	case 1:
		return "Sem 1"
	case 2:
		return "Sem 2"
	default:
		return "Both"
	}
}

func findIndex(name string) int {
	for i, s := range subjects {
		if strings.EqualFold(s.Name, name) {
			return i
		}
	}
	return -1
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

//
// ─────────────────────────────────────────────
// SUBJECT LIST + EDIT / DELETE
// ─────────────────────────────────────────────
//

func listSubjects() {
	fmt.Println("\n📚 SUBJECT LIST")
	fmt.Println("====================")

	if len(subjects) == 0 {
		fmt.Println("No subjects added yet.")
		return
	}

	for i, s := range subjects {
		fmt.Printf("%d. %s (%s) (%v)\n", i+1, s.Name, semLabel(s.Semester), s.Prerequisites)
	}

	fmt.Println("\nSelect a subject number (0 to go back):")
	var choice int
	fmt.Scanln(&choice)

	if choice <= 0 || choice > len(subjects) {
		return
	}

	subjectMenu(choice - 1)
}

func subjectMenu(index int) {
	s := subjects[index]

	fmt.Printf("\n📘 %s\n", s.Name)
	fmt.Println("1. Edit")
	fmt.Println("2. Delete")
	fmt.Println("3. Back")

	var choice int
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		editSubject(index)
	case 2:
		deleteSubject(index)
	}
}

func editSubject(index int) {
	s := &subjects[index]

	fmt.Printf("Name (%s): ", s.Name)
	var name string
	fmt.Scanln(&name)
	if name != "" {
		s.Name = name
	}

	fmt.Printf("Semester (%d): ", s.Semester)
	var sem int
	fmt.Scanln(&sem)
	if sem >= 0 && sem <= 2 {
		s.Semester = sem
	}

	fmt.Println("Re-enter prerequisites (blank to finish):")
	var prereqs []Prereq

	for {
		var p string
		fmt.Print("Prereq: ")
		fmt.Scanln(&p)
		if p == "" {
			break
		}

		var same string
		fmt.Print("Same-sem prereq? (y/n): ")
		fmt.Scanln(&same)

		prereqs = append(prereqs, Prereq{
			Name:    p,
			SameSem: same == "y",
		})
	}

	if len(prereqs) > 0 {
		s.Prerequisites = prereqs
	}

	save()
}

func deleteSubject(index int) {
	name := subjects[index].Name

	fmt.Printf("Delete %s? (y/n): ", name)
	var confirm string
	fmt.Scanln(&confirm)

	if confirm != "y" {
		return
	}

	subjects = append(subjects[:index], subjects[index+1:]...)

	for i := range subjects {
		var updated []Prereq
		for _, p := range subjects[i].Prerequisites {
			if p.Name != name {
				updated = append(updated, p)
			}
		}
		subjects[i].Prerequisites = updated
	}

	save()
}

//
// ─────────────────────────────────────────────
// ADD SUBJECT
// ─────────────────────────────────────────────
//

func addSubject() {
	var name string
	fmt.Print("Subject name: ")
	fmt.Scanln(&name)

	if findIndex(name) != -1 {
		fmt.Println("❌ Subject already exists.")
		return
	}

	var sem int
	fmt.Print("Semester (0 both / 1 / 2): ")
	fmt.Scanln(&sem)

	var prereqs []Prereq

	for {
		var p string
		fmt.Print("Prereq (blank to stop): ")
		fmt.Scanln(&p)

		if p == "" {
			break
		}

		var same string
		fmt.Print("Same-sem prereq? (y/n): ")
		fmt.Scanln(&same)

		prereqs = append(prereqs, Prereq{
			Name:    p,
			SameSem: same == "y",
		})
	}

	subjects = append(subjects, Subject{
		Name:          name,
		Semester:      sem,
		Prerequisites: prereqs,
	})

	save()
}

//
// ─────────────────────────────────────────────
// SCHEDULER (FIXED)
// ─────────────────────────────────────────────
//

func canTake(s Subject, completed map[string]bool, current []string) bool {
	for _, p := range s.Prerequisites {
		if p.SameSem {
			if !completed[p.Name] && !contains(current, p.Name) {
				return false
			}
		} else {
			if !completed[p.Name] {
				return false
			}
		}
	}
	return true
}

func generateSchedule(startSem, maxPerSem int) []SemesterPlan {
	var plan []SemesterPlan

	completed := make(map[string]bool)
	scheduled := make(map[string]bool)

	year := 1
	sem := startSem

	stuckCount := 0

	for len(scheduled) < len(subjects) {

		var available []Subject

		// find all candidates for this semester
		for _, s := range subjects {
			if scheduled[s.Name] {
				continue
			}

			if s.Semester != 0 && s.Semester != sem {
				continue
			}

			// only check against completed here (same-sem handled later)
			ok := true
			for _, p := range s.Prerequisites {
				if !p.SameSem && !completed[p.Name] {
					ok = false
					break
				}
			}

			if ok {
				available = append(available, s)
			}
		}

		if len(available) == 0 {
			stuckCount++

			// 🚨 detect infinite loop
			if stuckCount > len(subjects)*2 {
				fmt.Println("\n❌ ERROR: Cannot resolve prerequisites (deadlock).")
				fmt.Println("Remaining unscheduled subjects:")

				for _, s := range subjects {
					if !scheduled[s.Name] {
						fmt.Printf("- %s requires %v\n", s.Name, s.Prerequisites)
					}
				}

				return plan
			}

			// advance semester
			if sem == 2 {
				year++
				sem = 1
			} else {
				sem = 2
			}

			continue
		}

		// reset deadlock counter if we can progress
		stuckCount = 0

		sort.Slice(available, func(i, j int) bool {
			return available[i].Name < available[j].Name
		})

		var courses []string

		// build semester respecting same-sem prereqs
		for _, s := range available {
			if len(courses) >= maxPerSem {
				break
			}

			if canTake(s, completed, courses) {
				courses = append(courses, s.Name)
				scheduled[s.Name] = true
			}
		}

		// mark completed AFTER building semester
		for _, c := range courses {
			completed[c] = true
		}

		plan = append(plan, SemesterPlan{
			Year:    year,
			Sem:     sem,
			Courses: courses,
		})

		// move to next semester
		if sem == 2 {
			year++
			sem = 1
		} else {
			sem = 2
		}
	}

	return plan
}

//
// ─────────────────────────────────────────────
// TRANSCRIPT
// ─────────────────────────────────────────────
//

func printTranscript(plan []SemesterPlan) {
	fmt.Println("\n📜 FULL ACADEMIC TRANSCRIPT")
	fmt.Println("====================================")

	count := 1

	for _, p := range plan {
		fmt.Printf("\nYear %d – Semester %d\n", p.Year, p.Sem)

		for _, c := range p.Courses {
			fmt.Printf("%02d. %s\n", count, c)
			count++
		}
	}

	fmt.Println("====================================")
}

//
// ─────────────────────────────────────────────
// MAIN
// ─────────────────────────────────────────────
//

func main() {
	load()
	cleanData()

	for {
		fmt.Println("\n==== COURSE PLANNER ====")
		fmt.Println("1. Add subject")
		fmt.Println("2. View / Edit subjects")
		fmt.Println("3. Generate transcript")
		fmt.Println("4. Save & exit")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			addSubject()

		case 2:
			listSubjects()

		case 3:
			var start int
			fmt.Print("Starting semester (1 or 2): ")
			fmt.Scanln(&start)

			if start != 1 && start != 2 {
				start = 1
			}

			plan := generateSchedule(start, 4)
			printTranscript(plan)

		case 4:
			save()
			return
		}
	}
}
