.PHONY: build run docker k8s web-cm

build:
	go build -o bin/bill-app .

run:
	go run .

docker:
	docker build -t bill-app:latest .
	docker tag bill-app:latest registry.local/bill-app:latest

docker-push:
	docker push registry.local/bill-app:latest

# 将前端文件打包为 K8s ConfigMap（部署前执行一次）
web-cm:
	@echo "Generating bill-web-html ConfigMap..."
	@cd web && kubectl create configmap bill-web-html --from-file=. --dry-run=client -o yaml > ../k8s/web-html-configmap.yaml
	@echo "Done: k8s/web-html-configmap.yaml"

# 一键部署到 K8s
k8s: web-cm
	kubectl apply -f k8s/mysql/service.yaml
	kubectl apply -f k8s/mysql/statefulset.yaml
	kubectl apply -f k8s/configmap.yaml
	kubectl apply -f k8s/secret.yaml
	kubectl apply -f k8s/web-html-configmap.yaml
	kubectl apply -f k8s/nginx-configmap.yaml
	kubectl apply -f k8s/deployment.yaml
	kubectl apply -f k8s/service.yaml
	kubectl apply -f k8s/web-deployment.yaml
	kubectl apply -f k8s/web-service.yaml
	kubectl apply -f k8s/ingress.yaml

tidy:
	go mod tidy
