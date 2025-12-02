//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=City -source=./test/integration/app/config/city/model.go -driver=gorm
package city

func NewCityResource() CityResource {

}
