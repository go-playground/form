package form_test

import (
	"fmt"
	"net/url"

	"github.com/go-playground/form/v4"
)

func ExampleEncoder_Encode_topLevelMap() {
	values, err := form.NewEncoder().Encode(map[string]string{"a": "b"})
	if err != nil {
		panic(err)
	}

	// The key is [a]. URL encoding escapes the brackets.
	query := values.Encode()
	fmt.Println(query)

	parsed, err := url.ParseQuery(query)
	if err != nil {
		panic(err)
	}
	var decoded map[string]string
	if err := form.NewDecoder().Decode(&decoded, parsed); err != nil {
		panic(err)
	}
	fmt.Println(decoded["a"])

	// For a flat form, use the keys directly.
	flat := make(url.Values)
	for key, value := range decoded {
		flat.Set(key, value)
	}
	fmt.Println(flat.Encode())
	fmt.Println(flat.Get("a"))

	// Output:
	// %5Ba%5D=b
	// b
	// a=b
	// b
}
