package registry_usecase

var actionSynonyms = map[string]string{
	"read": "view", "list": "view", "show": "view", "get": "view",
	"detail": "view", "see": "view", "search": "view",
	"add": "create", "new": "create", "insert": "create",
	"remove": "delete", "destroy": "delete", "erase": "delete",
	"modify": "edit", "change": "edit",
	"accept": "approve", "decline": "reject", "deny": "reject",
	"send": "submit", "enable": "activate", "disable": "deactivate",
	"grant": "assign", "unassign": "revoke",
}

func isStandardAction(code string) bool {
	for _, action := range standardActions {
		if action[0] == code {
			return true
		}
	}
	return false
}