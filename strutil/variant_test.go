package strutil_test

import (
	"testing"

	"github.com/gomooth/utils/strutil"
	"github.com/stretchr/testify/assert"
)

func TestSnake(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple", "HelloWorld", "hello_world"},
		{"multiple caps", "HTMLElement", "html_element"},
		{"existing underscore", "hello_world", "hello_world"},
		{"mixed case", "XMLHttpRequest", "xml_http_request"},
		{"all caps", "HELLOWORLD", "helloworld"},
		{"empty", "", ""},
		{"single word", "hello", "hello"},
		{"numbers", "UserID42", "user_id42"},
		{"unicode", "ПриветМир", "привет_мир"},
		{"acronym", "JSONData", "json_data"},
		{"consecutive caps", "HTMLElement", "html_element"},
		{"complex", "MyHTTPRequest", "my_http_request"},
		{"cjk unicode", "用户ID", "用户_id"},
		{"underscore before upper", "hello_World", "hello_world"},
		{"hyphen separator", "hello-World", "hello-world"},
		{"dot separator", "hello.World", "hello.world"},
		{"number before upper", "4B", "4b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, strutil.Snake(tt.input))
		})
	}
}

func TestCamel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple", "hello_world", "HelloWorld"},
		{"multiple underscores", "this_is_a_test", "ThisIsATest"},
		{"no underscores", "hello", "Hello"},
		{"mixed case", "XML_http_request", "XmlHttpRequest"},
		{"empty", "", ""},
		{"single underscore", "a_b", "AB"},
		{"numbers", "user_id_42", "UserId42"},
		{"unicode", "привет_мир", "ПриветМир"},
		{"unicode with numbers", "user_ид_42", "UserИд42"},
		{"mixed unicode", "имя_пользователя", "ИмяПользователя"},
		{"leading underscore", "_hello", "Hello"},
		{"trailing underscore", "hello_", "Hello"},
		{"consecutive underscores", "hello__world", "HelloWorld"},
		{"kebab case", "hello-world", "HelloWorld"},
		{"mixed kebab and underscore", "hello-world_foo", "HelloWorldFoo"},
		{"screaming snake", "API_KEY", "ApiKey"},
		{"screaming snake multiple", "HTTP_REQUEST", "HttpRequest"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, strutil.Camel(tt.input))
		})
	}
}

func BenchmarkSnake(b *testing.B) {
	input := "ThisIsALongStringToTestPerformanceOfTheSnakeFunction"
	for i := 0; i < b.N; i++ {
		strutil.Snake(input)
	}
}

func BenchmarkCamel(b *testing.B) {
	input := "this_is_a_long_string_to_test_performance_of_the_camel_function"
	for i := 0; i < b.N; i++ {
		strutil.Camel(input)
	}
}
