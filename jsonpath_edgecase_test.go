// Copyright 2015, 2021; oliver, DoltHub Authors
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file or at
// https://opensource.org/licenses/MIT.

package jsonpath

import (
	"encoding/json"
	"errors"
	"regexp"
	"testing"
)

// Edge case tests - null handling, number comparisons, regex operations

func Test_jsonpath_null_in_the_middle(t *testing.T) {
	data := `{
  "head_commit": null,
 }
`

	var j interface{}

	json.Unmarshal([]byte(data), &j)

	res, err := JsonPathLookup(j, "$.head_commit.author.username")
	t.Log(res, err)
}

// Indexing, slicing, or filtering a JSON null must return
// ErrGetFromNullObj, like attribute access on null already does,
// instead of panicking on reflect.TypeOf(nil).Kind().
func Test_jsonpath_null_index_range_filter(t *testing.T) {
	var j interface{}
	if err := json.Unmarshal([]byte(`{"a": null}`), &j); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		"$.a[0]",
		"$.a[0,1]",
		"$.a[*]",
		"$.a[:]",
		"$.a[?(@ > 1)]",
	} {
		if _, err := JsonPathLookup(j, path); !errors.Is(err, ErrGetFromNullObj) {
			t.Errorf("%s: expected ErrGetFromNullObj, got %v", path, err)
		}
	}

	for _, path := range []string{"$[0]", "$[*]", "$[:]"} {
		if _, err := JsonPathLookup(nil, path); !errors.Is(err, ErrGetFromNullObj) {
			t.Errorf("%s on nil: expected ErrGetFromNullObj, got %v", path, err)
		}
	}
}

func Test_jsonpath_num_cmp(t *testing.T) {
	data := `{
	"books": [ 
                { "name": "My First Book", "price": 10 }, 
		{ "name": "My Second Book", "price": 20 } 
		]
}`
	var j interface{}
	json.Unmarshal([]byte(data), &j)
	res, err := JsonPathLookup(j, "$.books[?(@.price > 100)].name")
	if err != nil {
		t.Fatal(err)
	}
	arr := res.([]interface{})
	if len(arr) != 0 {
		t.Fatal("should return [], got: ", arr)
	}

}

func TestReg(t *testing.T) {
	r := regexp.MustCompile(`(?U).*REES`)
	t.Log(r)
	t.Log(r.Match([]byte(`Nigel Rees`)))

	res, err := JsonPathLookup(json_data, "$.store.book[?(@.author =~ /(?i).*REES/ )].author")
	t.Log(err, res)

	author := res.([]interface{})[0].(string)
	t.Log(author)
	if author != "Nigel Rees" {
		t.Fatal("should be `Nigel Rees` but got: ", author)
	}
}

var tcases_reg_op = []struct {
	Line string
	Exp  string
	Err  bool
}{
	{``, ``, true},
	{`xxx`, ``, true},
	{`/xxx`, ``, true},
	{`xxx/`, ``, true},
	{`'/xxx/'`, ``, true},
	{`"/xxx/"`, ``, true},
	{`/xxx/`, `xxx`, false},
	{`/π/`, `π`, false},
}

func TestRegOp(t *testing.T) {
	for idx, tcase := range tcases_reg_op {
		t.Logf("idx: %v, tcase: %v", idx, tcase)
		res, err := regFilterCompile(tcase.Line)
		if tcase.Err == true {
			if err == nil {
				t.Fatal("expect err but got nil")
			}
		} else {
			if res == nil || res.String() != tcase.Exp {
				t.Fatal("different. res:", res)
			}
		}
	}
}
