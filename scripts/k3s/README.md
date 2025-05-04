# k3s 개발환경 설정

로컬에서 k3s를 사용해 쿠버네티스 개발, 배포 테스트를 할 수 있는 환경을 구성합니다.

## k3s 설치

```shell
$ task install-k3s
```

이렇게 k3s 를 설치하면 `/etc/rancher/k3s/k3s.yaml` 설정파일을 `~/.kube/k3s.yaml` 파일로 복사합니다.
`kubectl` 은 기본적으로 `~/.kube/config` 파일을 참조하기 때문에, 설정파일을 사용하려면 다음과 같이 환경변수를 업데이트합니다.
```bash
export KUBECONFIG=~/.kube/config:~/.kube/k3s.yaml
```

## Tilt

Tilt 를 사용하면 로컬 개발 환경에서 애플리케이션 코드 수정, 빌드, k3s 배포까지 자동으로 할 수 있습니다.

Tilt 와 k3s 를 연동하려면 다음과 같은 점을 고려해야 합니다.
- k3s는 기본적으로 도커보다 가벼운 containerd 기반으로 동작하며, 도커에서 빌드한 이미지를 k3s 노드에서 바로 사용할 수 없습니다.
- k3s에서 containerd 대신 도커 런타임을 사용할 수 있지만, 이는 더 이상 권장되는 방법이 아닙니다.
- Tilt에서 빌드한 도커 이미지를 k3s 노드에서 사용할 수 있게 하려면 다음과 같은 방법들이 있습니다.
  - `nerdctl`을 사용해 containerd 기반 이미지를 빌드
  - 로컬 레지스트리를 설치 -> 도커 이미지를 로컬 레지스트리에 push -> k3s에서 로컬 레지스트리 이미지 pull 

### 설치

```shell
# Tilt 설치
$ task install-tilt

# 로컬 레지스트리 실행 및 k3s에서 로컬 레지스트리 인식 설정
$ task setup-registry
```

### 로컬 레지스트리 사용

```shell
# 로컬 레지스트리에 푸시
$ docker push localhost:5000/librarios:latest
```

## 호스트명 설정

k3s는 기본적으로 traefik 을 ingress 로 사용합니다.

k3s 클러스터 내부의 서비스를 `librarios.local`과 같은 이름으로 접속하려면 `/etc/hosts` 파일에 호스트명을 등록합니다.

```
127.0.0.1 librarios.local
```

