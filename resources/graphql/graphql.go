// Package graphqlschema embeds the GraphQL schema of the GraphQL page.
package graphqlschema

import _ "embed"

// SDL is schema.graphql, written with Lighthouse directives.
//
//go:embed schema.graphql
var SDL []byte
