package form_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-playground/form/v4"
)

func ExampleDecoder_Decode_httpHeader() {
	headers := make(http.Header)
	headers.Set("x-page", "3")
	headers.Add("x-tag", "alpha")
	headers.Add("X-Tag", "beta")

	// Set and Add canonicalize header names. Decode matches the keys exactly.
	var fields struct {
		Page int      `form:"X-Page"`
		Tags []string `form:"X-Tag"`
	}
	if err := form.NewDecoder().Decode(&fields, url.Values(headers)); err != nil {
		panic(err)
	}

	fmt.Println(fields.Page)
	fmt.Println(fields.Tags)
	// Output:
	// 3
	// [alpha beta]
}
