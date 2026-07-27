package server

type SessionManagerInterface interface {
	Get(sid string) (SessionInterface, bool)
	Put(sid string, si SessionInterface)
	Delete(sid string)
	Persist(si SessionInterface) error
}
