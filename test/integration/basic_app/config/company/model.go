package company

type Company struct {
	Id              uint
	Name            string
	YearsInBusiness int
	Industry        string
}

func (c Company) GetId() uint {
	return c.Id
}
