.PHONY: build run dev clean

build:
	cd frontend && npm run build
	cd backend && go build -o ../neta .

run: build
	./neta

clean:
	rm -f neta neta.db
	rm -rf backend/static/*
	touch backend/static/.gitkeep
	touch backend/static/index.html
