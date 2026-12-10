package server

import "github.com/gorilla/schema"

// Set a Decoder instance as a package global, because it caches
// meta-data about structs, and an instance can be shared safely.
var globalSchemaDecoder = schema.NewDecoder()
