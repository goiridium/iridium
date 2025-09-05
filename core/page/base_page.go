package page

type IPage interface {
	GetName() string
	GetSlug() string
}

type BasePage struct {
	Name string
	Slug string
}

func NewBasePage(name string, slug string) BasePage {
	return BasePage{
		Name: name,
		Slug: slug,
	}
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}
