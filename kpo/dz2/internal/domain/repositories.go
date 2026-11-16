package domain

type StudentRepository interface {
	Add(s *Student) error // ErrStudentExists, если id занят
	Save(s *Student) error
	Delete(id StudentID) error //ErrStudentNotFound
	FindByID(id StudentID) (*Student, error)
	FindAll() ([]*Student, error)
}

type RubricRepository interface {
	Get() (*Rubric, error)
	Save(r *Rubric) error
}

type StatementRepository interface {
	Get() (*Statement, error)
	Save(g *Statement) error
}
