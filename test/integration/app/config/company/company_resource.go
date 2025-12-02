//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Company -source=./test/integration/app/config/company/model.go -driver=array
package company

func NewCompanyResource() CompanyResource {

}
