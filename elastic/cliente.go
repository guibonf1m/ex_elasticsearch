package elastic

import (
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
)

func NewElasticClient(user, pass string) (*elasticsearch.Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}

	// Tentar criar o cliente
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar cliente Elasticsearch: %w", err)
	}

	// Testar a conexão imediatamente
	res, err := client.Ping()
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com Elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch não está respondendo (Status: %s)", res.Status())
	}

	return client, nil
}

// Função adicional para verificar saúde do cluster
func CheckClusterHealth(client *elasticsearch.Client) error {
	res, err := client.Cluster.Health()
	if err != nil {
		return fmt.Errorf("erro ao verificar saúde do cluster: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("cluster Elasticsearch com problemas (Status: %s)", res.Status())
	}

	return nil
}
