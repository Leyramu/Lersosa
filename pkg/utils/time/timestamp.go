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

package timeutil

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ToTimestamp preserves the absence of an optional time.
func ToTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}

// FromTimestamp converts an entry-validated timestamp; nil means no query bound.
func FromTimestamp(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}

// FromTimestampPtr preserves an absent optional timestamp.
func FromTimestampPtr(value *timestamppb.Timestamp) *time.Time {
	if value == nil {
		return nil
	}
	result := value.AsTime()
	return &result
}

// ValidateTimestamps rejects malformed timestamps, including nested request fields.
func ValidateTimestamps(message proto.Message) error {
	if message == nil {
		return nil
	}
	return validateTimestampMessage(message.ProtoReflect())
}

func validateTimestampMessage(message protoreflect.Message) error {
	if !message.IsValid() {
		return fmt.Errorf("invalid nested Proto message")
	}
	if message.Descriptor().FullName() == "google.protobuf.Timestamp" {
		fields := message.Descriptor().Fields()
		return (&timestamppb.Timestamp{Seconds: message.Get(fields.ByNumber(1)).Int(), Nanos: int32(message.Get(fields.ByNumber(2)).Int())}).CheckValid()
	}
	var result error
	message.Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		if field.Message() == nil {
			return true
		}
		switch {
		case field.IsMap():
			if field.MapValue().Message() != nil {
				value.Map().Range(func(_ protoreflect.MapKey, item protoreflect.Value) bool {
					result = validateTimestampMessage(item.Message())
					return result == nil
				})
			}
		case field.IsList():
			for i := 0; i < value.List().Len() && result == nil; i++ {
				result = validateTimestampMessage(value.List().Get(i).Message())
			}
		default:
			result = validateTimestampMessage(value.Message())
		}
		if result != nil {
			result = fmt.Errorf("%s: %w", field.Name(), result)
		}
		return result == nil
	})
	return result
}
