package main

import "fmt"

// Materia
type Subject struct {
	Name  string
	Grade float64
}

// Alumno
type Student struct {
	Name     string
	Subjects map[string]Subject
}

// Agregar materia
func (s *Student) AddSubject(name string, grade float64) {
	if s.Subjects == nil {
		s.Subjects = make(map[string]Subject)
	}

	s.Subjects[name] = Subject{
		Name:  name,
		Grade: grade,
	}
}

// Promedio
func (s Student) Average() float64 {
	total := 0.0

	for _, sub := range s.Subjects {
		total += sub.Grade
	}

	if len(s.Subjects) == 0 {
		return 0
	}

	return total / float64(len(s.Subjects))
}

// Mostrar información
func (s Student) Print() {
	fmt.Println("Alumno:", s.Name)

	for _, sub := range s.Subjects {
		fmt.Println("-", sub.Name, ":", sub.Grade)
	}

	fmt.Println("Promedio:", s.Average())
}

// Saber si está aprobado
func (s Student) IsApproved() bool {
	return s.Average() >= 70
}

// Buscar materia
func (s Student) FindSubject(name string) {
	subject, exists := s.Subjects[name]

	if exists {
		fmt.Println("Materia encontrada:")
		fmt.Println(subject.Name, "-", subject.Grade)
	} else {
		fmt.Println("La materia no existe")
	}
}

// Eliminar materia
func (s *Student) DeleteSubject(name string) {
	_, exists := s.Subjects[name]

	if exists {
		delete(s.Subjects, name)
		fmt.Println("Materia eliminada")
	} else {
		fmt.Println("La materia no existe")
	}
}

// Actualizar calificación
func (s *Student) UpdateGrade(name string, newGrade float64) {
	subject, exists := s.Subjects[name]

	if exists {
		subject.Grade = newGrade
		s.Subjects[name] = subject

		fmt.Println("Calificación actualizada")
	} else {
		fmt.Println("La materia no existe")
	}
}

// Mostrar materia con mayor calificación
func (s Student) HighestGradeSubject() {
	if len(s.Subjects) == 0 {
		fmt.Println("No hay materias")
		return
	}

	var best Subject

	for _, sub := range s.Subjects {
		if sub.Grade > best.Grade {
			best = sub
		}
	}

	fmt.Println("Materia con mayor calificación:")
	fmt.Println(best.Name, "-", best.Grade)
}

func main() {
	student := Student{Name: "Jungkook"}

	student.AddSubject("Matematicas", 80)
	student.AddSubject("Ciencias", 85)
	student.AddSubject("Educacion fisica", 100)
	student.AddSubject("Economia", 95)

	student.Print()

	// Saber si aprobó
	if student.IsApproved() {
		fmt.Println("El alumno esta aprobado")
	} else {
		fmt.Println("El alumno esta reprobado")
	}

	// Buscar materia
	student.FindSubject("Matematicas")

	// Actualizar calificación
	student.UpdateGrade("Ciencias", 100)

	// Mostrar mejor materia
	student.HighestGradeSubject()

	// Eliminar materia
	student.DeleteSubject("Economia")

	fmt.Println("\nDespues de cambios:")
	student.Print()
}
