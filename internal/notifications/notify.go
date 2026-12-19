package notifications

import (
	"fmt"

	"github.com/dcaceresc/buzon/fetcher"
)

// CountUnread counts unread emails across all stores, deduplicated by UID.
func CountUnread(emailsByAcct, folderEmails map[string][]fetcher.Email) int {
	count := 0
	seen := make(map[string]struct{})
	for _, emails := range emailsByAcct {
		for _, e := range emails {
			if e.IsRead {
				continue
			}
			key := fmt.Sprintf("%s:%d", e.AccountID, e.UID)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			count++
		}
	}
	for _, emails := range folderEmails {
		for _, e := range emails {
			if e.IsRead {
				continue
			}
			key := fmt.Sprintf("%s:%d", e.AccountID, e.UID)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			count++
		}
	}
	return count
}
