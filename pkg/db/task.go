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

package db

import (
	"fmt"

	entsql "entgo.io/ent/dialect/sql"

	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/db/ent/knowledge"
	"github.com/leyramu/lersosa/pkg/db/ent/knowledgedocument"
	"github.com/leyramu/lersosa/pkg/db/ent/knowledgeingestiontask"
	"github.com/leyramu/lersosa/pkg/security"
)

func ingestionTaskResource(scope security.DataScope, entity string, operation pkgEnt.Op) (string, int64, error) {
	switch entity {
	case pkgEnt.TypeKnowledgeIngestionTask:
		if operation == 0 || operation.Is(pkgEnt.OpUpdate|pkgEnt.OpUpdateOne) {
			return knowledgeingestiontask.FieldID, scope.IngestionTaskID, nil
		}
	case pkgEnt.TypeKnowledgeDocument:
		if operation == 0 || operation.Is(pkgEnt.OpUpdate|pkgEnt.OpUpdateOne) {
			return knowledgedocument.FieldID, scope.DocumentID, nil
		}
	case pkgEnt.TypeKnowledge:
		return knowledge.FieldDocumentID, scope.DocumentID, nil
	}
	return "", 0, fmt.Errorf("ingestion task cannot access %s with %s", entity, operation)
}

func ingestionTaskPredicate(field string, id int64) func(*entsql.Selector) {
	return func(selector *entsql.Selector) {
		selector.Where(entsql.EQ(selector.C(field), id))
	}
}

func guardIngestionTaskMutation(mutation pkgEnt.Mutation, scope security.DataScope) error {
	field, id, err := ingestionTaskResource(scope, mutation.Type(), mutation.Op())
	if err != nil {
		return err
	}
	if mutation.Op().Is(pkgEnt.OpCreate) {
		if value, set := mutation.Field(field); set && value != id {
			return fmt.Errorf("mutation conflicts with the claimed document")
		}
		return mutation.SetField(field, id)
	}
	guarded, ok := mutation.(tenantWhereMutation)
	if !ok {
		return fmt.Errorf("mutation cannot enforce the claimed task resource")
	}
	guarded.WhereP(ingestionTaskPredicate(field, id))
	return nil
}
