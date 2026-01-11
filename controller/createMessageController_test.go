package controller_test

import (
	"ameato/controller"
	"ameato/mocks"
	"ameato/model"
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
)

func TestCreateMessageController(t *testing.T) {

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockCreateMessageRepositoryInterface(ctrl)
	
	cases := []struct {
		name string
		in model.CreateMessage
		ret *model.Message
		retErr error
		expErr bool
	}{
		{
			name: "Create Successfully - 1",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: 0.5,
					Y: 0.5,
				},
			},
			ret: &model.Message{
					Content: "Hello",
					CreatedAt: time.Now().Unix(),
					Position: model.Position{X: 0.5, Y: 0.5},
				},
			
			retErr: nil,
			expErr: false,
		},
		{
			name: "Create Successfully - 2",
			in: model.CreateMessage{
				Content: "こんにちはこんにちはこんにちはこんにちはこんにちは",
				Position: model.Position{
					X: 0.5,
					Y: 0.5,
				},
			},
			ret: &model.Message{
				Content: "こんにちはこんにちはこんにちはこんにちはこんにちは",
				CreatedAt: time.Now().Unix(),
				Position: model.Position{X: 0.5, Y: 0.5},
			},
				
			retErr: nil,
			expErr: false,
		},
		
		{
			name: "Invalid Message Length - Empty",
			in: model.CreateMessage{
				Content: "",
				Position: model.Position{
					X: 0.5,
					Y: 0.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Message Length"),
			expErr: true,
		},
		{
			name: "Invalid Message Length - Too Long",
			in: model.CreateMessage{
				Content: "123456789_123456789_123456789_1",
				Position: model.Position{
					X: 0.5,
					Y: 0.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Message Length"),
			expErr: true,
		},
		
		{
			name: "Invalid X Position - 1",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: -0.5,
					Y: 0.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Position Range"),
			expErr: true,
		},
		{
			name: "Invalid X Position - 2",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: 1.5,
					Y: 0.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Position Range"),
			expErr: true,
		},
		{
			name: "Invalid Y Position - 1",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: 0.5,
					Y: -0.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Position Range"),
			expErr: true,
		},
		{
			name: "Invalid Y Position - 2",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: 0.5,
					Y: 1.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Position Range"),
			expErr: true,
		},
		{
			name: "Invalid XY Position",
			in: model.CreateMessage{
				Content: "Hello",
				Position: model.Position{
					X: -0.5,
					Y: 1.5,
				},
			},
			ret: nil,
			retErr: errors.New("invalid Position Range"),
			expErr: true,
		},	
	}

	for _, tc := range cases {
		
		t.Run(tc.name, func(t *testing.T) {


			if !tc.expErr {
				repo.EXPECT().CreateMessage(gomock.Any(), tc.in).Return(tc.ret, nil)
			}

			createController := controller.NewCreateMessageController(repo)

			msg, err := createController.CreateMessage(context.Background(), tc.in)

			if tc.expErr {
				if err == nil {
					t.Errorf("Expected error %v, got nil", tc.retErr)
				} else if err.Error() != tc.retErr.Error() {
					t.Errorf("Expected error %v, got %v", tc.retErr, err)
				}
				
			} else {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				if msg.Content != tc.ret.Content {
					t.Errorf("Expected content %s, got %s", tc.ret.Content, msg.Content)
				}
			}
			
		})
	}
}