package webhook

import (
	"encoding/json"

	"github.com/it-play/sandrone-code-review-bot/internal/core/access"
)

func IsBlockedPayload(payload []byte) bool {
	type account struct {
		Login string `json:"login"`
	}
	type repository struct {
		Owner    account `json:"owner"`
		FullName string  `json:"full_name"`
	}
	type authored struct {
		User account `json:"user"`
	}
	var event struct {
		Sender       account    `json:"sender"`
		Repository   repository `json:"repository"`
		PullRequest  authored   `json:"pull_request"`
		Issue        authored   `json:"issue"`
		Comment      authored   `json:"comment"`
		Installation struct {
			Account account `json:"account"`
		} `json:"installation"`
		Repositories        []repository `json:"repositories"`
		RepositoriesAdded   []repository `json:"repositories_added"`
		RepositoriesRemoved []repository `json:"repositories_removed"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		return false
	}
	if access.IsBlockedLogin(event.Sender.Login) || access.IsBlockedLogin(event.Installation.Account.Login) ||
		access.IsBlockedLogin(event.PullRequest.User.Login) || access.IsBlockedLogin(event.Issue.User.Login) ||
		access.IsBlockedLogin(event.Comment.User.Login) || isBlockedRepository(event.Repository.Owner.Login, event.Repository.FullName) {
		return true
	}
	for _, repositories := range [][]repository{event.Repositories, event.RepositoriesAdded, event.RepositoriesRemoved} {
		for _, repo := range repositories {
			if !isBlockedRepository(repo.Owner.Login, repo.FullName) {
				return false
			}
		}
	}
	return len(event.Repositories)+len(event.RepositoriesAdded)+len(event.RepositoriesRemoved) > 0
}

func isBlockedRepository(owner, fullName string) bool {
	fullNameOwner, _ := splitFullName(fullName)
	return access.IsBlockedLogin(owner) || access.IsBlockedLogin(fullNameOwner)
}
