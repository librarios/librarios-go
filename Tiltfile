use_external_db = os.getenv('EXTERNAL_DB_ENABLED', 'false')
namespace = os.getenv('NAMESPACE', 'default')

print('Building docker image...')

docker_build('localhost:5000/librarios',
    context='.',
    dockerfile='build/package/librarios.Dockerfile',
    extra_tag=['latest'],
)

print('Deploy to k3s cluster using helm chart...')

allow_k8s_contexts('k3s')

if use_external_db == 'true':
    external_db_ip = os.getenv('EXTERNAL_DB_IP', '127.0.0.1')
    external_db_port = os.getenv('EXTERNAL_DB_PORT', '5432')
    external_db_password = os.getenv('EXTERNAL_DB_PASSWORD', '')
    k8s_yaml(helm('./deployments/k8s/external-db',
        name='postgres',
        namespace=namespace,
        values=['./deployments/k8s/external-db/values.yaml'],
        set=[
            'service.targetIP={ip}'.format(ip=external_db_ip),
            'service.targetPort={port}'.format(port=external_db_port),
        ],
    ))
    k8s_yaml(helm('./deployments/k8s/librarios',
        name='librarios',
        namespace=namespace,
        values=['./deployments/k8s/librarios/values.yaml'],
        set=[
            'image.repository=localhost:5000/librarios',
            'image.tag=latest',
            'secret.databasePassword={password}'.format(password=external_db_password),
        ]
    ))
else:
    k8s_yaml(helm('./deployments/k8s/internal-db',
        name='postgres',
        namespace=namespace,
        values=['./deployments/k8s/internal-db/values.yaml'],
    ))
    k8s_yaml(helm('./deployments/k8s/librarios',
        name='librarios',
        namespace=namespace,
        values=['./deployments/k8s/librarios/values.yaml'],
        set=[
            'image.repository=localhost:5000/librarios',
            'image.tag=latest',
        ]
    ))
