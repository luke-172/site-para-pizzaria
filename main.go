package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"
)

type Produto struct {
	Nome        string
	Descricao   string
	Preco       float64
	Imagem      string
	Categoria   string
	ID          int
}

type Promocao struct {
	Titulo      string
	Descricao   string
	Desconto    string
	ValidoAte   string
	ID          int
}

type Reserva struct {
	Nome        string
	Email       string
	Telefone    string
	Data        string
	Hora        string
	Pessoas     int
	Observacoes string
}

type MensagemContato struct {
	Nome     string
	Email    string
	Telefone string
	Assunto  string
	Mensagem string
}

type DadosPagina struct {
	Titulo      string
	Ativo       string
	Destaques   []Produto
	Promocoes   []Promocao
	Cardapio    struct {
		Pizzas    []Produto
		Massas    []Produto
		Bebidas   []Produto
		Sobremesas []Produto
	}
	Reserva     Reserva
	Mensagem    MensagemContato
	MensagemSucesso string
	MensagemErro    string
}

var (
	produtos = []Produto{
		{ID: 1, Nome: "Pizza Margherita", Descricao: "Molho de tomate, mussarela, manjericão fresco", Preco: 49.90, Categoria: "Pizzas", Imagem: "/static/margherita.jpg"},
		{ID: 2, Nome: "Pizza Pepperoni", Descricao: "Mussarela e pepperoni", Preco: 55.90, Categoria: "Pizzas", Imagem: "/static/pepperoni.jpg"},
		{ID: 3, Nome: "Pizza Quatro Queijos", Descricao: "Mussarela, provolone, parmesão e gorgonzola", Preco: 59.90, Categoria: "Pizzas", Imagem: "/static/quatro-queijos.jpg"},
		{ID: 4, Nome: "Pizza Calabresa", Descricao: "Molho de tomate, mussarela e calabresa", Preco: 52.90, Categoria: "Pizzas", Imagem: "/static/calabresa.jpg"},
		{ID: 5, Nome: "Pizza Vegetariana", Descricao: "Berinjela, abobrinha, pimentão e mussarela", Preco: 57.90, Categoria: "Pizzas", Imagem: "/static/vegetariana.jpg"},
		{ID: 6, Nome: "Spaghetti Carbonara", Descricao: "Ovos, queijo pecorino, pancetta", Preco: 42.50, Categoria: "Massas", Imagem: "/static/carbonara.jpg"},
		{ID: 7, Nome: "Fettuccine Alfredo", Descricao: "Massa fresca com molho cremoso de queijo", Preco: 45.90, Categoria: "Massas", Imagem: "/static/alfredo.jpg"},
		{ID: 8, Nome: "Penne ao Pesto", Descricao: "Massa penne com molho pesto tradicional", Preco: 39.90, Categoria: "Massas", Imagem: "/static/pesto.jpg"},
		{ID: 9, Nome: "Lasagna", Descricao: "Camadas de massa, carne moída e molho bechamel", Preco: 48.50, Categoria: "Massas", Imagem: "/static/lasagna.jpg"},
		{ID: 10, Nome: "Refrigerante 350ml", Descricao: "Coca-Cola, Guaraná, Fanta", Preco: 7.50, Categoria: "Bebidas", Imagem: "/static/refrigerante.jpg"},
		{ID: 11, Nome: "Suco Natural 500ml", Descricao: "Laranja, Limão, Maracujá", Preco: 12.90, Categoria: "Bebidas", Imagem: "/static/suco.jpg"},
		{ID: 12, Nome: "Água Mineral", Descricao: "Com ou sem gás", Preco: 5.00, Categoria: "Bebidas", Imagem: "/static/agua.jpg"},
		{ID: 13, Nome: "Tiramisù", Descricao: "Clássica sobremesa italiana com café e mascarpone", Preco: 18.90, Categoria: "Sobremesas", Imagem: "/static/tiramisu.jpg"},
		{ID: 14, Nome: "Cannoli Siciliano", Descricao: "Massa crocante recheada com ricota doce", Preco: 15.90, Categoria: "Sobremesas", Imagem: "/static/cannoli.jpg"},
		{ID: 15, Nome: "Panna Cotta", Descricao: "Creme italiano com calda de frutas vermelhas", Preco: 16.90, Categoria: "Sobremesas", Imagem: "/static/panna-cotta.jpg"},
	}

	promocoes = []Promocao{
		{ID: 1, Titulo: "Combo Família", Descricao: "2 pizzas grandes + refrigerante 2L", Desconto: "20% OFF", ValidoAte: "30/12/2025"},
		{ID: 2, Titulo: "Terça da Massa", Descricao: "Todas as massas com 15% de desconto", Desconto: "15% OFF", ValidoAte: "Toda terça-feira"},
		{ID: 3, Titulo: "Pizza + Sobremesa", Descricao: "1 Pizza Média + 1 Sobremesa + Refrigerante", Desconto: "COMBO ESPECIAL", ValidoAte: "Sexta a Domingo"},
		{ID: 4, Titulo: "Pizza Do Chef", Descricao: "Mussarela de Búfala, Tomate Cereja, Rúcula", Desconto: "10% OFF", ValidoAte: "Durante o mês"},
	}

	reservas []Reserva
	mensagensContato []MensagemContato
)

var templates = make(map[string]*template.Template)

func main() {
	carregarTemplates()
	
	http.HandleFunc("/", HomePage)
	http.HandleFunc("/sobre", SobrePage)
	http.HandleFunc("/cardapio", CardapioPage)
	http.HandleFunc("/contato", ContatoPage)
	http.HandleFunc("/contato/enviar", EnviarContatoHandler)
	http.HandleFunc("/promocoes", PromocoesPage)
	http.HandleFunc("/reservas", ReservasPage)
	http.HandleFunc("/reservas/enviar", EnviarReservaHandler)
	http.HandleFunc("/pedido/adicionar", AdicionarPedidoHandler)
	http.HandleFunc("/pedido/finalizar", FinalizarPedidoHandler)
	
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	
	fmt.Println("🍕 Servidor Sabor Italiano está rodando em http://localhost:8080")
	fmt.Println("📞 Contato: /contato")
	fmt.Println("📅 Reservas: /reservas")
	fmt.Println("📋 Cardápio: /cardapio")
	fmt.Println("🏷️  Promoções: /promocoes")
	
	http.ListenAndServe(":8080", nil)
}

func carregarTemplates() {
	templates["home"] = template.Must(template.ParseFiles("templates/layout.html", "templates/home.html"))
	templates["sobre"] = template.Must(template.ParseFiles("templates/layout.html", "templates/sobre.html"))
	templates["cardapio"] = template.Must(template.ParseFiles("templates/layout.html", "templates/cardapio.html"))
	templates["contato"] = template.Must(template.ParseFiles("templates/layout.html", "templates/contato.html"))
	templates["promocoes"] = template.Must(template.ParseFiles("templates/layout.html", "templates/promocoes.html"))
	templates["reservas"] = template.Must(template.ParseFiles("templates/layout.html", "templates/reservas.html"))
	templates["sucesso"] = template.Must(template.ParseFiles("templates/layout.html", "templates/sucesso.html"))
}

func HomePage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Pizzaria Sabor Italiano",
		Ativo:  "home",
		Destaques: []Produto{
			produtos[0],
			produtos[5],
			produtos[1],
		},
		Promocoes: promocoes[:2],
	}
	templates["home"].Execute(w, dados)
}

func SobrePage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Sobre Nós - Sabor Italiano",
		Ativo:  "sobre",
	}
	templates["sobre"].Execute(w, dados)
}

func CardapioPage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Cardápio - Sabor Italiano",
		Ativo:  "cardapio",
	}
	
	for _, produto := range produtos {
		switch produto.Categoria {
		case "Pizzas":
			dados.Cardapio.Pizzas = append(dados.Cardapio.Pizzas, produto)
		case "Massas":
			dados.Cardapio.Massas = append(dados.Cardapio.Massas, produto)
		case "Bebidas":
			dados.Cardapio.Bebidas = append(dados.Cardapio.Bebidas, produto)
		case "Sobremesas":
			dados.Cardapio.Sobremesas = append(dados.Cardapio.Sobremesas, produto)
		}
	}
	
	templates["cardapio"].Execute(w, dados)
}

func ContatoPage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Contato - Sabor Italiano",
		Ativo:  "contato",
	}
	
	mensagem := r.URL.Query().Get("mensagem")
	if mensagem == "sucesso" {
		dados.MensagemSucesso = "Mensagem enviada com sucesso! Entraremos em contato em breve."
	}
	
	templates["contato"].Execute(w, dados)
}

func EnviarContatoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/contato", http.StatusSeeOther)
		return
	}

	mensagem := MensagemContato{
		Nome:     r.FormValue("nome"),
		Email:    r.FormValue("email"),
		Telefone: r.FormValue("telefone"),
		Assunto:  r.FormValue("assunto"),
		Mensagem: r.FormValue("mensagem"),
	}
	
	if mensagem.Nome == "" || mensagem.Email == "" || mensagem.Mensagem == "" {
		dados := DadosPagina{
			Titulo:      "Contato - Sabor Italiano",
			Ativo:       "contato",
			MensagemErro: "Por favor, preencha todos os campos obrigatórios.",
			Mensagem:    mensagem,
		}
		templates["contato"].Execute(w, dados)
		return
	}
	
	mensagensContato = append(mensagensContato, mensagem)
	
	// Redirecionar com mensagem de sucesso
	http.Redirect(w, r, "/contato?mensagem=sucesso", http.StatusSeeOther)
}

func PromocoesPage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo:    "Promoções - Sabor Italiano",
		Ativo:     "promocoes",
		Promocoes: promocoes,
	}
	templates["promocoes"].Execute(w, dados)
}

func ReservasPage(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Reservas - Sabor Italiano",
		Ativo:  "reservas",
	}
	
	// Verificar se há mensagem de sucesso
	mensagem := r.URL.Query().Get("mensagem")
	if mensagem == "sucesso" {
		dados.MensagemSucesso = "Reserva realizada com sucesso! Você receberá uma confirmação por email."
	}
	
	templates["reservas"].Execute(w, dados)
}

func EnviarReservaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/reservas", http.StatusSeeOther)
		return
	}
	
	// Processar formulário
	reserva := Reserva{
		Nome:        r.FormValue("nome"),
		Email:       r.FormValue("email"),
		Telefone:    r.FormValue("telefone"),
		Data:        r.FormValue("data"),
		Hora:        r.FormValue("hora"),
		Pessoas:     func() int { 
			p := r.FormValue("pessoas")
			if p == "" { return 0 }
			var num int
			fmt.Sscanf(p, "%d", &num)
			return num
		}(),
		Observacoes: r.FormValue("observacoes"),
	}
	
	if reserva.Nome == "" || reserva.Email == "" || reserva.Telefone == "" || reserva.Data == "" || reserva.Hora == "" || reserva.Pessoas == 0 {
		dados := DadosPagina{
			Titulo:      "Reservas - Sabor Italiano",
			Ativo:       "reservas",
			MensagemErro: "Por favor, preencha todos os campos obrigatórios.",
			Reserva:     reserva,
		}
		templates["reservas"].Execute(w, dados)
		return
	}
	
	dataReserva, err := time.Parse("2006-01-02", reserva.Data)
	if err != nil {
		dados := DadosPagina{
			Titulo:      "Reservas - Sabor Italiano",
			Ativo:       "reservas",
			MensagemErro: "Data inválida. Use o formato DD/MM/AAAA.",
			Reserva:     reserva,
		}
		templates["reservas"].Execute(w, dados)
		return
	}
	
	if dataReserva.Before(time.Now().AddDate(0, 0, -1)) {
		dados := DadosPagina{
			Titulo:      "Reservas - Sabor Italiano",
			Ativo:       "reservas",
			MensagemErro: "A data da reserva não pode ser no passado.",
			Reserva:     reserva,
		}
		templates["reservas"].Execute(w, dados)
		return
	}
	
	reservas = append(reservas, reserva)
	
	http.Redirect(w, r, "/reservas?mensagem=sucesso", http.StatusSeeOther)
}

func AdicionarPedidoHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/cardapio?adicionado=true", http.StatusSeeOther)
}

func FinalizarPedidoHandler(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{
		Titulo: "Pedido Finalizado - Sabor Italiano",
		Ativo:  "cardapio",
		MensagemSucesso: "Pedido realizado com sucesso! Em breve entraremos em contato para confirmar.",
	}
	
	sucessoTemplate := template.Must(template.ParseFiles("templates/layout.html", "templates/sucesso.html"))
	sucessoTemplate.Execute(w, dados)
}