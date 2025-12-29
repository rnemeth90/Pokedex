package command

type Command struct {
	Name        string
	Description string
	Callback    func(...string) error
}
