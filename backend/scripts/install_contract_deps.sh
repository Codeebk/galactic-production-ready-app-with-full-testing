#!/bin/bash

# Script to install OpenAPI validation dependencies for contract testing
cd "$(dirname "$0")" || exit
cd .. || exit

echo "Installing kin-openapi for schema validation..."
go get github.com/getkin/kin-openapi/openapi3
go get github.com/getkin/kin-openapi/openapi3filter
go get github.com/getkin/kin-openapi/routers/gorillamux

echo "Dependencies installed successfully."