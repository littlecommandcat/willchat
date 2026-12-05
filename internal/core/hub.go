package core

import (
	"encoding/json"
	"log"
	"sync"
	"sync/atomic"
)

var ConnectionCount atomic.Int64

type Client struct {
	MemberID string
	GroupID  []string
	Send     chan []byte
	member   any
}

type Hub struct {
	memberResponse func(string) (any, error)
	mu             sync.Mutex
	clients        map[*Client]struct{}
	members        map[string]map[*Client]struct{}
}

// SetMemberResponse configures the public member representation used by presence events.
func (h *Hub) SetMemberResponse(resolve func(string) (any, error)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.memberResponse = resolve
}

func (h *Hub) resolveMember(memberID string) any {
	h.mu.Lock()
	resolve := h.memberResponse
	h.mu.Unlock()
	if resolve != nil {
		member, err := resolve(memberID)
		if err == nil {
			return member
		}
		log.Printf("presence member lookup failed member_id=%s: %v", memberID, err)
	}
	return map[string]string{"id": memberPrefix + memberID}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]struct{}),
		members: make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) Register(memberID string, groupID []string) *Client {
	client := &Client{MemberID: memberID, GroupID: groupID, Send: make(chan []byte, 16), member: h.resolveMember(memberID)}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client] = struct{}{}
	if h.members[memberID] == nil {
		defer h.presenceLocked(client.member, memberID, groupID, WSEventEnum.MemberOnline)
		h.members[memberID] = make(map[*Client]struct{})
	}
	h.members[memberID][client] = struct{}{}
	log.Printf("Register ws as %s, %s", memberID, groupID)
	ConnectionCount.Add(1)
	return client
}

func (h *Hub) AddGroup(memberID, groupID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	var member any
	for client := range h.members[memberID] {
		member = client.member
		if containsGroup(client.GroupID, groupID) {
			continue
		}

		client.GroupID = append(client.GroupID, groupID)
	}
	if member != nil {
		h.presenceLocked(member, memberID, []string{groupID}, WSEventEnum.MemberOnline)
	}
}

func (h *Hub) RemoveGroup(memberID, groupID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.members[memberID] {
		for i, id := range client.GroupID {
			if id != groupID {
				continue
			}

			client.GroupID = append(
				client.GroupID[:i],
				client.GroupID[i+1:]...,
			)
			break
		}
	}
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closeLocked(client)
}

func (h *Hub) CloseMember(memberID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.members[memberID] {
		h.closeLocked(client)
	}
}

func (h *Hub) BroadcastOnlyMember(memberID string, event WSEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("marshal websocket event failed: %v", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.members[memberID] {
		select {
		case client.Send <- payload:
		default:
			h.closeLocked(client)
		}
	}
}

func (h *Hub) BroadcastOnlyGroup(groupID string, event WSEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("marshal websocket event failed: %v", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		if !containsGroup(client.GroupID, groupID) {
			continue
		}

		select {
		case client.Send <- payload:
		default:
			h.closeLocked(client)
		}
	}
}

// func (h *Hub) Broadcast(groupID string, event WSEvent) {
// 	h.BroadcastAll(event)
// }

func (h *Hub) BroadcastAll(event WSEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		select {
		case client.Send <- payload:
		default:
			h.closeLocked(client)
		}
	}
}

func (h *Hub) closeLocked(client *Client) {
	if _, ok := h.clients[client]; !ok {
		return
	}
	delete(h.clients, client)
	delete(h.members[client.MemberID], client)
	close(client.Send)
	ConnectionCount.Add(-1)
	if len(h.members[client.MemberID]) == 0 {
		delete(h.members, client.MemberID)
		h.presenceLocked(client.member, client.MemberID, client.GroupID, WSEventEnum.MemberOffline)
	}
}

// presenceLocked tells everyone sharing a group with memberID that they went online/offline.
func (h *Hub) presenceLocked(member any, memberID string, groups []string, event wsEventType) {
	payload, err := json.Marshal(WSEvent{Event: event, Payload: map[string]any{"member": member}})
	if err != nil {
		return
	}
	for client := range h.clients {
		if client.MemberID == memberID || !sharesGroup(client.GroupID, groups) {
			continue
		}
		select {
		case client.Send <- payload:
		default:
			h.closeLocked(client)
		}
	}
}

// OnlineFor lists online members (external IDs) sharing a group with memberID.
func (h *Hub) OnlineFor(memberID string, groups []string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	seen := map[string]struct{}{}
	online := []string{}
	for client := range h.clients {
		if _, ok := seen[client.MemberID]; ok || client.MemberID == memberID || !sharesGroup(client.GroupID, groups) {
			continue
		}
		seen[client.MemberID] = struct{}{}
		online = append(online, memberPrefix+client.MemberID)
	}
	return online
}

func sharesGroup(a, b []string) bool {
	for _, id := range a {
		if containsGroup(b, id) {
			return true
		}
	}
	return false
}

func containsGroup(groups []string, groupID string) bool {
	for _, id := range groups {
		if id == groupID {
			return true
		}
	}
	return false
}
