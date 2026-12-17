package test

import (
	"markitoit-svc-golden/internal/domain/types"
	"strings"
)

var VALID_USERNAME string = "test-username@gmail.com"
var NOT_VALID_USERNAME string = "test-username-"
var VALID_HASH string = strings.Repeat("a", types.HASH_HOW_MANY_CHARS)
var NOT_VALID_HASH string = strings.Repeat("a", types.HASH_HOW_MANY_CHARS-1)
var VALID_TAGS string = "tag1,tag2"
var NOT_VALID_TAGS string = "n-"
var VALID_ID string = "920e00e0-e677-43ba-aada-c1f657f1350d"
var NOT_VALID_ID string = "not-valid-id"
