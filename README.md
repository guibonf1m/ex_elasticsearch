# Elasticsearch Go Project

Projeto em Go para demonstrar integração com Elasticsearch e Kibana usando Docker.

## 🚀 Tecnologias

- **Go 1.21+**
- **Elasticsearch 8.10.2**
- **Kibana 8.10.2**
- **Docker & Docker Compose**

## 📁 Estrutura do Projeto

```
ElasticSearch/
├── main.go              # Conexão e exemplo de estrutura POI
├── docker-compose.yml   # Configuração Docker
├── domain/
│   └── poi.go          # Estruturas de dados POI
├── elastic/
│   └── cliente.go      # Cliente Elasticsearch
├── go.mod              # Dependências Go
└── README.md           # Documentação
```

## 🔧 Como executar

### 1. Clonar o repositório:
```bash
git clone https://github.com/SEU_USUARIO/elasticsearch-go-project.git
cd elasticsearch-go-project
```

### 2. Subir Elasticsearch e Kibana:
```bash
docker-compose up -d
```

### 3. Executar aplicação Go:
```bash
go run main.go
```

### 4. Acessar Kibana:
- URL: http://localhost:5601
- Dev Tools: http://localhost:5601/app/dev_tools#/console

## 📝 Exemplos de uso no Kibana

### Criar índice com mapping:
```json
PUT /pois
{
  "mappings": {
    "properties": {
      "id": {"type": "keyword"},
      "osm_id": {"type": "keyword"},
      "type": {"type": "keyword"},
      "category_name": {"type": "keyword"},
      "category_value": {"type": "keyword"},
      "name": {
        "type": "text",
        "fields": {"keyword": {"type": "keyword"}}
      },
      "location": {"type": "geo_point"}
    }
  }
}
```

### Inserir documento:
```json
POST /pois/_doc/1
{
  "id": "1",
  "osm_id": "123",
  "type": "restaurante",
  "category_name": "food",
  "category_value": "italian",
  "name": "Pizzaria Central",
  "location": {
    "lat": -23.5505,
    "lon": -46.6333
  }
}
```

### Buscar documentos:
```json
GET /pois/_search
{
  "query": {
    "match": {
      "name": "Pizzaria Central"
    }
  }
}
```

## 🛠️ Funcionalidades

- ✅ Conexão com Elasticsearch
- ✅ Tratamento de erros (conexão, índice inexistente, documento não encontrado)
- ✅ Estruturas de dados tipadas (POI)
- ✅ Verificação de saúde do cluster
- ✅ Containerização com Docker

## 📦 Dependências

```bash
go get github.com/elastic/go-elasticsearch/v8
