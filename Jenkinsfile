pipeline {
    agent any
    environment {
        HARBOR_ADDR = '10.255.133.215:80'
        IMAGE       = 'library/bill-app'
        TAG         = "v${env.BUILD_NUMBER}"
        K8S_HOST    = 'root@10.255.133.213'
        K8S_NS      = 'learn'
    }
    stages {
        stage('Checkout') {
            steps {
                git branch: 'main',
                    url: 'git@github.com:chenxinyang031128/bill-app-go.git'
            }
        }
        stage('Docker Build & Push') {
            steps {
                sh "docker build -t ${HARBOR_ADDR}/${IMAGE}:${TAG} ."
                sh "docker push ${HARBOR_ADDR}/${IMAGE}:${TAG}"
            }
        }
        stage('Deploy Backend') {
            steps {
                sh "ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} set image deployment/bill-app bill-app=${HARBOR_ADDR}/${IMAGE}:${TAG}"
                sh "ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} rollout status deployment/bill-app"
            }
        }
        stage('Update Frontend') {
            steps {
                sh """
                ssh -o StrictHostKeyChecking=no ${K8S_HOST} 'kubectl -n ${K8S_NS} create configmap bill-web-html \
                  --from-file=web/ --dry-run=client -o yaml | kubectl apply -f -'
                ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} rollout restart deployment/bill-web
                """
            }
        }
    }
    post {
        success {
            echo "Deploy succeeded: ${HARBOR_ADDR}/${IMAGE}:${TAG}"
        }
        failure {
            echo "Deploy failed!"
        }
    }
}
