package store

import "database/sql"

// taskTreeIDs 返回根任务及其全部后代任务 ID（广度优先，去重）。
func taskTreeIDs(tx *sql.Tx, roots []string) ([]string, error) {
	seen := map[string]bool{}
	ids := make([]string, 0, len(roots))
	queue := make([]string, 0, len(roots))
	for _, root := range roots {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		ids = append(ids, root)
		queue = append(queue, root)
	}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		rows, err := tx.Query(`SELECT id FROM tasks WHERE parent_id = ?`, parent)
		if err != nil {
			return nil, err
		}
		children := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			children = append(children, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		for _, id := range children {
			if seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
			queue = append(queue, id)
		}
	}
	return ids, nil
}
