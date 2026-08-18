package cursor

type Group struct{ items map[string]Cursor }

func NewGroup() *Group { return &Group{items: map[string]Cursor{}} }

func (g *Group) Set(c Cursor) { g.items[c.Topic] = c }

func (g *Group) Get(topic string) (Cursor, bool) {
	c, ok := g.items[topic]
	return c, ok
}
