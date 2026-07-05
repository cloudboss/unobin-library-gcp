package mmunobin

type Product struct {
	Name        string
	APIName     string
	BaseURL     string
	ServiceSlug string
	Alias       string
	Resources   []Resource
}

type Resource struct {
	Name         string
	Key          string
	GoName       string
	OutputGoName string
	URLs         URLs
	Verbs        Verbs
	UpdateMask   bool
	Async        *Async
	Fields       []Field
	Report       ExceptionReport
}

type Field struct {
	Path             []string
	APIName          string
	UBName           string
	GoName           string
	Kind             FieldKind
	Required         bool
	Optional         bool
	Input            bool
	Output           bool
	OutputValue      bool
	DefaultFromAPI   bool
	DefaultValue     any
	Sensitive        bool
	Replace          bool
	Pointer          bool
	GoType           string
	UBTag            string
	Type             Type
	Constraints      []Constraint
	ExceptionReasons []string
}

type FieldKind string

const (
	FieldKindParameter FieldKind = "parameter"
	FieldKindProperty  FieldKind = "property"
)

type URLs struct {
	Create string
	Read   string
	Update string
	Delete string
}

type Verbs struct {
	Create string
	Read   string
	Update string
	Delete string
}

type Async struct {
	Type                   string
	Actions                []string
	OperationBaseURL       string
	ResourceInsideResponse bool
}

type Type struct {
	Kind    string
	GoType  string
	Element *Type
	Value   *Type
	Fields  []Field
}

type Constraint struct {
	Kind   string
	Values []string
}

type ReportMode string

const (
	ReportModeGenerated           ReportMode = "generated"
	ReportModeGeneratedWithCommon ReportMode = "generated-with-common"
	ReportModeManual              ReportMode = "manual"
	ReportModeNeedsReview         ReportMode = "needs-review"
)

type ExceptionReport struct {
	Product             string     `json:"product"`
	Resource            string     `json:"resource"`
	Key                 string     `json:"key"`
	Mode                ReportMode `json:"mode"`
	Reasons             []string   `json:"reasons"`
	SourceFiles         []string   `json:"source_files,omitempty"`
	RecommendedNextStep string     `json:"recommended_next_step,omitempty"`
}
