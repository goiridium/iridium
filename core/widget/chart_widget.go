package widget

//
//import (
//	"encoding/json"
//	"github.com/asosick/iridium/network/wrapper"
//	"github.com/asosick/iridium/view/widgets"
//	"net/http"
//	"strings"
//)
//
//type ChartWidget struct {
//	BaseWidget
//	Type    string                 `json:"type"`
//	Data    map[string]interface{} `json:"data"`
//	Options map[string]interface{} `json:"options,omitempty"`
//}
//
//func NewChart(slug string) *ChartWidget {
//	if !strings.HasPrefix(slug, "/") {
//		slug = "/" + slug
//	}
//	slug = "/widgets/chart" + slug
//
//	return &ChartWidget{
//		BaseWidget: BaseWidget{
//			Name: slug,
//			Slug: slug,
//		},
//		Type:    "line",
//		Data:    make(map[string]interface{}),
//		Options: make(map[string]interface{}),
//	}
//}
//
//func (c *ChartWidget) SetName(name string) *ChartWidget {
//	c.Name = name
//	return c
//}
//
//func (c *ChartWidget) SetType(_type string) *ChartWidget {
//	c.Type = _type
//	return c
//}
//
//func (c *ChartWidget) SetData(data map[string]interface{}) *ChartWidget {
//	c.Data = data
//	return c
//}
//
//func (c *ChartWidget) SetOptions(options map[string]interface{}) *ChartWidget {
//	c.Options = options
//	return c
//}
//
//func (c *ChartWidget) ToJSON() (string, error) {
//	jsonData, err := json.Marshal(c)
//	if err != nil {
//		return "", err
//	}
//	return string(jsonData), nil
//}
//
//func (c *ChartWidget) RegisterRoutes(mux wrapper.Mux) {
//	mux.HandleFunc(c.Slug, func(w http.ResponseWriter, r *http.Request) {
//		cWidget := widgets.ChartWidget{
//			Title: c.Name,
//			Data:  c.Data,
//		}
//		err := cWidget.Component().Render(r.Context(), w)
//		if err != nil {
//			return
//		}
//	})
//}
