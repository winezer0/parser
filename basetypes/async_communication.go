package basetypes

// AsyncCommunicationProtocol describes explicit task handles and output arguments using 1-based positions.
type AsyncCommunicationProtocol struct {
	CallbackArgument int `yaml:"callback_argument,omitempty"`
	InputArgument    int `yaml:"input_argument,omitempty"`
	InputParameter   int `yaml:"input_parameter,omitempty"`
	HandleArgument   int `yaml:"handle_argument,omitempty"`
	ResultArgument   int `yaml:"result_argument,omitempty"`
}
