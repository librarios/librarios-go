print("Building docker image...")

docker_build(
    'localhost:5000/librarios',
    context='.',
    dockerfile='build/package/librarios.Dockerfile',
    extra_tag=['latest'],
)

print("Deploy to k3s cluster using helm chart...")

allow_k8s_contexts('k3s')

k8s_yaml(
    helm(
        './deployments/k8s/postgres',
        name='postgres',
        namespace='default',
        values=['./deployments/k8s/postgres/values.yaml'],
        set=[
            'service.targetIP=192.168.11.20',
            'service.targetPort=25432',
        ],
    )
)

k8s_yaml(
    helm(
        './deployments/k8s/librarios',
        name='librarios',
        namespace='default',
        values=['./deployments/k8s/librarios/values.yaml'],
        set=[
            'image.repository=localhost:5000/librarios',
            'image.tag=latest',
        ]
    )
)
