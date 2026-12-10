package registry_usecase

// PermissionEntry adalah satu entri hak akses pada payload registrasi
// (kontrak hak akses Bagian 5.1).
type PermissionEntry struct {
	Slug              string
	Name              string
	Description       string
	Domain            string
	ActionDescription string
}

// Slug adalah hasil pemecahan slug domain.entitas.aksi.
type Slug struct {
	Domain string
	Entity string
	Action string
}

// StandardAction adalah aksi dari kosakata standar kontrak (Bagian 2.5.1).
type StandardAction struct {
	Code        string
	Description string
}
