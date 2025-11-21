NAME = my_url_shortener
SRC = main.go db.go algo.go handler.go

all: $(NAME)

$(NAME):
	go build -o $(NAME) $(SRC)

clean:
	rm -f $(NAME)
	rm -f urls.db

re: clean all