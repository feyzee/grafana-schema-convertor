package main

// Common structs for V1 and V2 schema
type Common struct {
}

// Grafana schemas are converted to Go struct from JSON using this tool - https://github.com/mholt/json-to-go
// Schema for V1Schema is from the Grafana docs here - https://grafana.com/docs/grafana/v12.2/dashboards/build-dashboards/view-dashboard-json-model/
type V1Schema struct {
	ID            int    `json:"id"`
	UID           string `json:"uid"`
	Title         string `json:"title"`
	Tags          []any  `json:"tags"`
	Style         string `json:"style"`
	Timezone      string `json:"timezone"`
	Editable      bool   `json:"editable"`
	HideControls  bool   `json:"hideControls"`
	GraphTooltip  int    `json:"graphTooltip"`
	Refresh       string `json:"refresh"`
	SchemaVersion int    `json:"schemaVersion"`
	Version       int    `json:"version"`
	Links         []any  `json:"links"`

	Panels []struct {
		Type    string `json:"type"`
		Title   string `json:"title"`
		GridPos struct {
			X int `json:"x"`
			Y int `json:"y"`
			W int `json:"w"`
			H int `json:"h"`
		} `json:"gridPos"`
		ID      int    `json:"id"`
		Mode    string `json:"mode"`
		Content string `json:"content"`
	} `json:"panels"`

	Time struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"time"`

	Timepicker struct {
		Collapse    bool   `json:"collapse"`
		Enable      bool   `json:"enable"`
		Notice      bool   `json:"notice"`
		Now         bool   `json:"now"`
		Hidden      bool   `json:"hidden"`
		NowDelay    string `json:"nowDelay"`
		QuickRanges []struct {
			Display string `json:"display"`
			From    string `json:"from"`
			To      string `json:"to"`
		} `json:"quick_ranges"`
		RefreshIntervals []string `json:"refresh_intervals"`
		Status           string   `json:"status"`
		Type             string   `json:"type"`
	} `json:"timepicker"`

	Templating struct {
		Enable bool `json:"enable"`
		List   []struct {
			AllFormat string `json:"allFormat"`
			Current   struct {
				Tags  []any  `json:"tags"`
				Text  string `json:"text"`
				Value string `json:"value"`
			} `json:"current"`
			Datasource  any    `json:"datasource"`
			IncludeAll  bool   `json:"includeAll"`
			Multi       bool   `json:"multi"`
			MultiFormat string `json:"multiFormat"`
			Name        string `json:"name"`
			Options     []struct {
				Selected bool   `json:"selected"`
				Text     string `json:"text"`
				Value    string `json:"value"`
			} `json:"options"`
			Query   string `json:"query"`
			Refresh bool   `json:"refresh"`
			Regex   string `json:"regex"`
			Type    string `json:"type"`
		} `json:"list"`
	} `json:"templating"`

	Annotations struct {
		List []any `json:"list"`
	} `json:"annotations"`
}

// Schema for V2Schema is from the Grafana docs here - https://grafana.com/docs/grafana/latest/observability-as-code/schema-v2/
type V2Schema struct {
	Annotations  []any          `json:"annotations"`
	CursorSync   string         `json:"cursorSync"`
	Editable     bool           `json:"editable"`
	Elements     map[string]any `json:"elements"`
	Layout       []any          `json:"layout"`
	Links        []any          `json:"links"`
	LiveNow      bool           `json:"liveNow"`
	Preload      bool           `json:"preload"`
	Tags         []any          `json:"tags"`
	TimeSettings V2TimeSettings `json:"timeSettings"`
	Title        string         `json:"title"`
	Variables    []any          `json:"variables"`
}

type V2AutoGridLayout struct {
	Kind string `json:"kind"`
	Spec struct {
		ColumnWidthMode string `json:"columnWidthMode"`
		Items           []any  `json:"items"`
		FillScreen      bool   `json:"fillScreen"`
		MaxColumnCount  int    `json:"maxColumnCount"`
		RowHeightMode   string `json:"rowHeightMode"`
	} `json:"spec"`
}

type V2RowsLayout struct {
	Kind string `json:"kind"`
	Spec struct {
		ColumnWidthMode string `json:"columnWidthMode"`
		Items           []any  `json:"items"`
		FillScreen      bool   `json:"fillScreen"`
		MaxColumnCount  int    `json:"maxColumnCount"`
		RowHeightMode   string `json:"rowHeightMode"`
	} `json:"spec"`
}

type V2TabsLayout struct {
	Kind string `json:"kind"`
	Spec struct {
		ColumnWidthMode string `json:"columnWidthMode"`
		Items           []any  `json:"items"`
		FillScreen      bool   `json:"fillScreen"`
		MaxColumnCount  int    `json:"maxColumnCount"`
		RowHeightMode   string `json:"rowHeightMode"`
	} `json:"spec"`
}

type V2TimeSettings struct {
	AutoRefresh          string   `json:"autoRefresh"`
	AutoRefreshIntervals []string `json:"autoRefreshIntervals"`
	FiscalYearStartMonth int      `json:"fiscalYearStartMonth"`
	From                 string   `json:"from"`
	HideTimepicker       bool     `json:"hideTimepicker"`
	Timezone             string   `json:"timezone"`
	To                   string   `json:"to"`
}
