package models

type Job struct {
	Id             uint
	Name           string
	Role           string
	YearsOfService int
}

func (j Job) GetId() uint {
	return j.Id
}

func (j Job) SetId(id uint) {
	j.Id = id
}
