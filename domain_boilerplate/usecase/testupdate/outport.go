package testupdate

import (
	"boilerplate-go/domain_boilerplate/model/repository"
)

type Outport interface {
	repository.FindOneTestByIDRepo
	repository.SaveTestRepo
}
