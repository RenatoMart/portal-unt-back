// Package concurrencia define el error de conflicto de versión (control de concurrencia optimista).
package concurrencia

// Conflicto indica que alguien guardó una versión más nueva mientras se editaba.
// Actual es el estado vigente (para que el panel muestre las diferencias o permita sobrescribir).
type Conflicto struct {
	Version int
	Actual  any
	Por     string // nombre de quien guardó la versión vigente (si se conoce)
}

func (c *Conflicto) Error() string { return "otra persona guardó cambios mientras editabas" }
