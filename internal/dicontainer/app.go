package dicontainer

import "github.com/av-belyakov/placeholder_misp/v2/interfaces"

// NewDIContainer ленивая инициализация DI контейнера
func NewDIContainer(rootDir string, ch chan interfaces.Messager) *DiContainer {
	return &DiContainer{
		rootDir: rootDir,
		ch:      ch,
	}
}
