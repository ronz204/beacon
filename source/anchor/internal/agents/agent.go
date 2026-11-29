package agents

import "github.com/ronz204/beacon/source/anchor/internal/domain/blocks"

type Moment string

const (
	MomentStart   Moment = "start"
	MomentCompact Moment = "compact"
	MomentEdit    Moment = "edit"
)

func Moments() []Moment {
	return []Moment{MomentStart, MomentCompact, MomentEdit}
}

type Part string

const (
	PartGuide      Part = "guide"
	PartAttributes Part = "attributes"
	PartImport     Part = "import"
	PartPermission Part = "permission"
	PartPolicy     Part = "permissions"
	PartHooks      Part = "hooks"
	PartReinject   Part = "reinject"
	PartPrecommit  Part = "precommit"
	PartGuard      Part = "guard"
	PartRule       Part = "rule"
	PartSkill      Part = "skill"
)

type PieceKind string

const (
	PieceRule  PieceKind = "rule"
	PieceSkill PieceKind = "skill"
)

type Piece struct {
	Kind    PieceKind
	Name    string
	Content string
}

type Options struct {
	Hooks     bool
	Reinject  bool
	Precommit bool
	Policy    bool
	Pieces    []Piece
	Retired   []Piece
}

type BlockFile struct {
	Path     string
	Part     Part
	Block    blocks.Block
	Preamble string
}

type EntryFile struct {
	Path    string
	Part    Part
	Entries []blocks.Entry
}

type ManagedFile struct {
	Path    string
	Part    Part
	Content string
}

type Contribution struct {
	Blocks  []BlockFile
	Entries []EntryFile
	Files   []ManagedFile
	Retired []ManagedFile
}

type Agent interface {
	Name() string
	Moments() []Moment
	Contribute(options Options) (Contribution, error)
}
