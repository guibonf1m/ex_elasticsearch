package main

import (
	"encoding/json"
	"fmt"
	"log"

	"elastic-project/domain"
	"elastic-project/elastic"
)

func main() {
	// Testar a conexão
	es, err := elastic.NewElasticClient("", "")
	if err != nil {
		log.Fatalf("Erro ao criar cliente: %v", err)
	}

	res, err := es.Info()
	if err != nil {
		log.Fatalf("Erro de conexão: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Fatalf("Erro na resposta: %s", res.String())
	}

	fmt.Println("✅ Conexão com Elasticsearch estabelecida!")
	fmt.Println("🔗 Elasticsearch está rodando em: http://localhost:9200")
	fmt.Println("🔗 Kibana está disponível em: http://localhost:5601")

	// Mostrar exemplo da estrutura POI
	showPOIExample()
}

func showPOIExample() {
	poi := domain.POI{
		ID:            "1",
		OSMID:         "123",
		Type:          "restaurante",
		CategoryName:  "food",
		CategoryValue: "italian",
		Name:          "Pizzaria Central",
		Location:      domain.Location{Lat: -23.5505, Lon: -46.6333},
	}

	data, _ := json.MarshalIndent(poi, "", "  ")

	fmt.Println("\n📋 Exemplo de estrutura POI em JSON:")
	fmt.Println(string(data))
	fmt.Println("\n📝 Use esse formato no Kibana Dev Tools para inserir dados!")
}
