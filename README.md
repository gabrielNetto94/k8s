# ⚡ Guia Rápido — Subindo o Cluster

Todos os comandos na ordem, sem enrolação.

---

## 1. Iniciar o Minikube

```bash
minikube start --driver=docker --cpus=2 --memory=4096
minikube addons enable ingress
minikube addons enable metrics-server
```

## 2. Build das imagens no Minikube

```bash
# OBRIGATÓRIO: redireciona o Docker para o daemon do Minikube
eval $(minikube docker-env)

# Build
cd /home/gabriel/Desktop/k8s
docker build -t todo-backend:latest ./backend
docker build -t todo-frontend:latest ./frontend

# Conferir
docker images | grep todo
```

## 3. Deploy dos manifests (em ordem)

```bash
kubectl apply -f k8s/00-namespace.yaml
kubectl apply -f k8s/01-configmap.yaml
kubectl apply -f k8s/02-secret.yaml
kubectl apply -f k8s/03-postgres-pvc.yaml
kubectl apply -f k8s/04-postgres.yaml
kubectl apply -f k8s/05-redis.yaml
kubectl apply -f k8s/06-backend.yaml
kubectl apply -f k8s/07-frontend-nginx-config.yaml
kubectl apply -f k8s/08-frontend.yaml
kubectl apply -f k8s/09-ingress.yaml
```

Ou tudo de uma vez:

```bash
kubectl apply -f k8s/
```

## 4. Verificar se tudo subiu

```bash
# Aguardar todos ficarem Running
kubectl get pods -n todo-app -w

# Ver tudo (pods, services, deployments)
kubectl get all -n todo-app
```

## 5. Acessar a aplicação

**Opção A — Mais rápida (minikube service):**
```bash
minikube service frontend-service -n todo-app
```

**Opção B — Via Ingress:**
```bash
echo "$(minikube ip) todo.local" | sudo tee -a /etc/hosts
# Acesse: http://todo.local
```

**Opção C — Via port-forward:**
```bash
kubectl port-forward svc/frontend-service 3000:80 -n todo-app
# Acesse: http://localhost:3000
```

---

## 🧹 Limpar tudo

```bash
kubectl delete -f k8s/
minikube stop        # preserva o cluster
minikube delete      # apaga tudo
```
