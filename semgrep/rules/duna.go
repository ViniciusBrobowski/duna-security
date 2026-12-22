package teste

// Arquivo de TESTE da regra duna-url-com-credencial-no-codigo (não é compilado).
// "ruleid:" marca a linha seguinte como achado esperado; "ok:" como NÃO achado.

// ruleid: duna-url-com-credencial-no-codigo
const ruim1 = "amqp://duna:segredo123@rabbitmq:5672/"

// ruleid: duna-url-com-credencial-no-codigo
const ruim2 = "postgres://app:senha@db:5432/duna"

// ok: duna-url-com-credencial-no-codigo
const bom1 = "amqp://rabbitmq:5672/"

// ok: duna-url-com-credencial-no-codigo
var bom2 = "amqp://%s:%s@rabbitmq:5672/"

// ok: duna-url-com-credencial-no-codigo
var bom3 = "redis://redis:6379/0"
