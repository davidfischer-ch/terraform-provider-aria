// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Precision of the numbers read from an API, wide enough to carry a 64 bits integer unchanged.
const DYNAMIC_NUMBER_PRECISION = 512

// Return the Terraform value of a decoded JSON document, the way Terraform's jsondecode does:
// objects become objects, arrays become tuples, nulls stay untyped.
//
// The document must have been decoded with json.Decoder.UseNumber, so that numbers keep their
// exact value.
func JSONToValue(ctx context.Context, document any) (attr.Value, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	switch typed := document.(type) {
	case nil:
		return types.DynamicNull(), diags
	case bool:
		return types.BoolValue(typed), diags
	case string:
		return types.StringValue(typed), diags
	case json.Number:
		number, _, err := big.ParseFloat(
			typed.String(),
			10,
			DYNAMIC_NUMBER_PRECISION,
			big.ToNearestEven,
		)
		if err != nil {
			diags.AddError(
				"Client error",
				fmt.Sprintf("Unable to convert number %s, got error: %s", typed, err))
			return types.DynamicNull(), diags
		}
		return types.NumberValue(number), diags
	case []any:
		elementTypes := make([]attr.Type, 0, len(typed))
		elements := make([]attr.Value, 0, len(typed))
		for _, item := range typed {
			element, someDiags := JSONToValue(ctx, item)
			diags.Append(someDiags...)
			if diags.HasError() {
				return types.DynamicNull(), diags
			}
			elementTypes = append(elementTypes, element.Type(ctx))
			elements = append(elements, element)
		}
		tuple, someDiags := types.TupleValue(elementTypes, elements)
		diags.Append(someDiags...)
		return tuple, diags
	case map[string]any:
		attributeTypes := make(map[string]attr.Type, len(typed))
		attributes := make(map[string]attr.Value, len(typed))
		for _, key := range slices.Sorted(maps.Keys(typed)) {
			attribute, someDiags := JSONToValue(ctx, typed[key])
			diags.Append(someDiags...)
			if diags.HasError() {
				return types.DynamicNull(), diags
			}
			attributeTypes[key] = attribute.Type(ctx)
			attributes[key] = attribute
		}
		object, someDiags := types.ObjectValue(attributeTypes, attributes)
		diags.Append(someDiags...)
		return object, diags
	}

	// Panic is intentional: this is a programming bug, not a runtime error.
	panic(fmt.Sprintf("Internal error: unexpected JSON value %v of type %T.", document, document))
}
