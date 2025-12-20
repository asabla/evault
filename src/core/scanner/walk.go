package scanner

type Walker struct {
	Root string
}

func NewWalker(root string) *Walker {
	return &Walker{Root: root}
}

func (w *Walker) Walk() error {
	return nil
}
