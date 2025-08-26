package entity

import (
	"boilerplate-go/domain_boilerplate/model/vo"
	"time"
)

type Test struct {
	ID      vo.TestID `bson:"_id" json:"id"`
	Created time.Time `bson:"created" json:"created"`
	Updated time.Time `bson:"updated" json:"updated"`

	// edit or add new necessary field here ...
}

type TestCreateRequest struct {
	RandomString string    `json:"-"`
	Now          time.Time `json:"-"`

	// edit or add new necessary field for create request here ...

}

func (r TestCreateRequest) Validate() error {

	// validate the create request here ...

	return nil
}

func NewTest(req TestCreateRequest) (*Test, error) {

	err := req.Validate()
	if err != nil {
		return nil, err
	}

	id, err := vo.NewTestID(req.RandomString, req.Now)
	if err != nil {
		return nil, err
	}

	var obj Test
	obj.ID = id
	obj.Created = req.Now
	obj.Updated = req.Now

	// another field input here ...

	return &obj, nil
}

type TestUpdateRequest struct {
	Now time.Time `json:"-"`

	// add new necessary field to update request here ...

}

func (r TestUpdateRequest) Validate() error {

	// validate the update request here ...

	return nil
}

func (r *Test) Update(req TestUpdateRequest) error {

	err := req.Validate()
	if err != nil {
		return err
	}

	r.Updated = req.Now

	// update field here ...

	return nil
}
