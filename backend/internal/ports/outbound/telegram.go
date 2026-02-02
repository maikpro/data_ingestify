package output

import "context"

type ITelegramBot interface {
	SendMessage(ctx context.Context, text string) error
}
