package todo

type CreateInput struct {
	Task        string
	Description string
	Done        bool
}

type UpdateInput struct {
	Task        string
	Description string
	Done        bool
}
