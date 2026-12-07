package sync

import (
	"encoding/json"
	"fmt"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

func (e *Engine) push(client *Client, token string) (int, error) {
	deviceID := e.getState("device_id")
	if deviceID == "" {
		deviceID = uuid.NewString()
		e.setState("device_id", deviceID)
	}
	total := 0
	for {
		pending, err := e.changes.Pending(100)
		if err != nil {
			return total, err
		}
		if len(pending) == 0 {
			break
		}
		req := PushRequest{DeviceID: deviceID}
		ids := make([]int64, 0, len(pending))
		entities := make([]model.Change, len(pending))
		for i, c := range pending {
			updatedAt := changeTimestamp(c)
			req.Mutations = append(req.Mutations, Mutation{
				MutationID: fmt.Sprintf("%s-%d", deviceID, c.ID),
				Entity:     c.Entity,
				EntityID:   c.EntityID,
				Op:         c.Op,
				Payload:    json.RawMessage(c.Payload),
				UpdatedAt:  updatedAt,
			})
			ids = append(ids, c.ID)
			entities[i] = c
		}
		resp, err := client.Push(token, req)
		if err != nil {
			return total, err
		}
		conflicts := map[string]PushResult{}
		for _, r := range resp.Results {
			if r.Status == "conflict" && len(r.ServerPayload) > 0 {
				conflicts[r.MutationID] = r
			}
		}
		for i, m := range req.Mutations {
			if r, ok := conflicts[m.MutationID]; ok {
				if err := e.syncDB.ApplyRemote(m.Entity, m.EntityID, r.ServerPayload); err != nil {
					return total, fmt.Errorf("应用冲突版本失败: %w", err)
				}
				_ = entities[i].ID
			}
		}
		if len(conflicts) > 0 {
			e.hub.Notify(fmt.Sprintf("同步冲突 %d 条：已采用服务端较新版本", len(conflicts)))
		}
		if err := e.changes.MarkSynced(ids); err != nil {
			return total, err
		}
		total += len(ids)
		if len(pending) < 100 {
			break
		}
	}
	return total, nil
}

func (e *Engine) pull(client *Client, token string) (int, error) {
	cursor := e.getCursor()
	applied := 0
	for {
		resp, err := client.Pull(token, cursor, 500)
		if err != nil {
			return applied, err
		}
		for _, change := range resp.Changes {
			if err := e.syncDB.Apply(change.Entity, change.EntityID, change.Payload); err != nil {
				return applied, fmt.Errorf("应用远端变更失败: %w", err)
			}
			cursor = change.Seq
			applied++
		}
		e.setCursor(cursor)
		if !resp.HasMore || len(resp.Changes) == 0 {
			break
		}
	}
	return applied, nil
}
