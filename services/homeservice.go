package services

type HomeService struct{}

func (g *HomeService) Greet(name string) string {
	return "Hello " + name + "!"
}
