/*
 * Copyright (c) 2026 Leyramu Group. All rights reserved.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
 *
 * For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at 2038322151@qq.com.
 *
 * The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
 *
 * By using this project, users acknowledge and agree to abide by these terms and conditions.
 */

package observability

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// Operation measures one application step. Names must be static identifiers;
// request arguments, identities and credentials must never be used as labels.
type Operation struct {
	ctx        context.Context
	span       trace.Span
	started    time.Time
	attributes []attribute.KeyValue
	duration   metric.Float64Histogram
}

type operationIdentity struct{ layer, name string }

var operationCallers sync.Map

// StartOperation identifies the calling Go method. The program counter cache
// avoids repeated symbol parsing; no request data participates in identity.
func StartOperation(ctx context.Context) (context.Context, *Operation) {
	pc, _, _, _ := runtime.Caller(1)
	identity, ok := operationCallers.Load(pc)
	if !ok {
		function := "unknown"
		if caller := runtime.FuncForPC(pc); caller != nil {
			function = caller.Name()
		}
		identity, _ = operationCallers.LoadOrStore(pc, identifyOperation(function))
	}
	operation, ok := identity.(operationIdentity)
	if !ok {
		operation = identifyOperation("unknown")
	}
	attributes := []attribute.KeyValue{attribute.String("operation.layer", operation.layer), attribute.String("operation.name", operation.name)}
	ctx, span := otel.Tracer("lersosa/operation").Start(ctx, operation.name, trace.WithAttributes(attributes...))
	duration, err := otel.Meter("lersosa/operation").Float64Histogram("lersosa.operation.duration", metric.WithUnit("s"))
	if err != nil {
		otel.Handle(err)
	}
	return ctx, &Operation{ctx: ctx, span: span, started: time.Now(), attributes: attributes, duration: duration}
}

func identifyOperation(function string) operationIdentity {
	layer := "internal"
	switch {
	case strings.Contains(function, "/internal/executor/"):
		layer = "executor"
	case strings.Contains(function, "/internal/adapter/") && strings.Contains(function, "/rpc."):
		layer = "adapter"
	case strings.Contains(function, "/internal/application/"):
		layer = "application"
	case strings.Contains(function, "/gatewayimpl/database.") && strings.Contains(function, "Mapper)."):
		layer = "mapper"
	}
	name := strings.TrimPrefix(function, "github.com/leyramu/lersosa/app/")
	name = strings.NewReplacer("/", ".", "(*", "", ")", "").Replace(name)
	return operationIdentity{layer: layer, name: name}
}

// End receives the address of a named error result so deferred calls observe
// the actual returned error, including explicit return expressions.
func (operation *Operation) End(result *error) {
	defer operation.span.End()
	var err error
	if result != nil {
		err = *result
	}
	if err == nil {
		err = operation.ctx.Err()
	}
	attributes := operation.attributes
	if err != nil {
		kind := "error"
		if errors.Is(err, context.Canceled) {
			kind = "canceled"
		} else if errors.Is(err, context.DeadlineExceeded) {
			kind = "deadline_exceeded"
		}
		attributes = append(attributes, attribute.String("error.type", kind))
		// Avoid exporting arbitrary error text that may contain sensitive values.
		operation.span.SetStatus(codes.Error, kind)
		operation.span.SetAttributes(attribute.String("error.type", kind))
	}
	if operation.duration != nil {
		operation.duration.Record(operation.ctx, time.Since(operation.started).Seconds(), metric.WithAttributes(attributes...))
	}
}
