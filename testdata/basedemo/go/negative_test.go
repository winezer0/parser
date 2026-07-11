package main

// This file for negative test: the code in string literals and comments should NOT be extracted.
// Comment contains: func commentFunc() string { return "fake" }
// Comment contains: type CommentType struct { Name string }

var code = `func hiddenFunc() string { return "hidden" }`

func realFunc() string {
	/*
		func blockCommentFunc() int {
			return 42
		}
	*/
	return "real"
}
