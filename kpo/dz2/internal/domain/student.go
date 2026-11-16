package domain

// идентичность определяется id, а не имя (два студента с одинаковым ФИО — разные люди)

type Student struct {
	id   StudentID
	name FullName
}

func NewStudent(id StudentID, name FullName) *Student { return &Student{id: id, name: name} }
func (s *Student) GetID() StudentID                   { return s.id }
func (s *Student) GetName() FullName                  { return s.name }
func (s *Student) Rename(n FullName)                  { s.name = n }
