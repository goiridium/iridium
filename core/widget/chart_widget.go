package widget

import "encoding/json"

type ChartWidget struct {
	BaseWidget
	Type    string                 `json:"type"`
	Data    map[string]interface{} `json:"data"`
	Options map[string]interface{} `json:"options,omitempty"`
}

func NewChart(name string) *ChartWidget {
	return &ChartWidget{
		BaseWidget: BaseWidget{
			Name: name,
		},
		Type:    "line",
		Data:    make(map[string]interface{}),
		Options: make(map[string]interface{}),
	}
}

func (c *ChartWidget) SetType(_type string) *ChartWidget {
	c.Type = _type
	return c
}

func (c *ChartWidget) SetData(data map[string]interface{}) *ChartWidget {
	c.Data = data
	return c
}

func (c *ChartWidget) SetOptions(options map[string]interface{}) *ChartWidget {
	c.Options = options
	return c
}

func (c *ChartWidget) ToJSON() (string, error) {
	jsonData, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}
