print("""
-----------------------------------------------------------------
✨ Building docker image...
-----------------------------------------------------------------
""".strip())

docker_build(
    'localhost:5000/librarios',
    context='.',
    dockerfile='build/package/librarios.Dockerfile',
    extra_tag=['latest'],
)

print("""
-----------------------------------------------------------------
✨ Deploy to k3s cluster...
-----------------------------------------------------------------
""".strip())

allow_k8s_contexts('k3s')

k8s_yaml([
    'deployments/k8s/librarios-deployment.yaml',
    'deployments/k8s/librarios-svc.yaml',
    'deployments/k8s/librarios-ingress.yaml',
    'deployments/k8s/postgres-nas-svc.yaml',
    'deployments/k8s/postgres-nas-endpoints.yaml',
])
