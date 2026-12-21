package seen

type Node interface {
	Transformer
	Kind() string
}
