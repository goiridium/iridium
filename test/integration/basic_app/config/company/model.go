package company

type Company struct {
	ID              uint
	Name            string
	YearsInBusiness int
	Industry        string
}

func (c Company) GetID() uint {
	return c.ID
}
