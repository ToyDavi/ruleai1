package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
)

type Prompt struct {
	Prompt *string `json:"prompt"`
}

func Sortear(emocao, frase string) string {
	numero := rand.IntN(3) + 1

	// fallback pra não quebrar
	if frase == "" {
		frase = "algo"
	}

	switch emocao {

	case "feliz":
		if numero == 1 {
			return "Olá! Claro. " + frase + " para você."
		} else if numero == 2 {
			return "Salve! Vamos nessa. " + frase + " para você. Vamos lá?"
		}
		return "Opa! Vamos buildar juntos. " + frase + " para ti. Bora lá?"

	case "raiva":
		if numero == 1 {
			return "Certo. " + frase + " para te ajudar."
		} else if numero == 2 {
			return "Claro. " + frase + "."
		}
		return "Certo. " + frase + " para você."
	}

	// fallback seguro
	return frase
}

func ResponderRotaV1(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != "POST" {
		w.WriteHeader(405)
		w.Write([]byte("You can only POST"))
		return
	}

	var prompt Prompt

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&prompt)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Malformed JSON"))
		return
	}

	if prompt.Prompt == nil || strings.TrimSpace(*prompt.Prompt) == "" {
		w.WriteHeader(400)
		w.Write([]byte("The prompt cannot be blank."))
		return
	}

	texto := strings.ToLower(*prompt.Prompt)

	// =============================
	// 🧠 CONSTRUÇÃO DA FRASE BASE
	// =============================

	frase := ""

	hasCriar := strings.Contains(texto, "crie") ||
		strings.Contains(texto, "criar") ||
		strings.Contains(texto, "cria")

	hasJogo := strings.Contains(texto, "jogo")
	hasRPG := strings.Contains(texto, "rpg")
	hasAventura := strings.Contains(texto, "aventura")

	if hasCriar {
		frase = "Vou criar"
	}

	if hasCriar && hasJogo {
		frase += " um jogo"
	}

	if hasJogo && hasRPG {
		frase += " de RPG"
	}

	if hasAventura {
		frase += " de aventura"
	}

	// =============================
	// 🎭 EMOÇÃO / TOM
	// =============================

	if strings.Contains(texto, "olá") ||
		strings.Contains(texto, "oi") ||
		strings.Contains(texto, "opa") ||
		strings.Contains(texto, "salve") ||
		strings.Contains(texto, "mano") ||
		strings.Contains(texto, "cara") {

		frase = Sortear("feliz", frase)

	} else if strings.Contains(texto, "vai logo") ||
		strings.Contains(texto, "anda rápido") {

		frase = Sortear("raiva", frase)
	}

	// =============================
	// ❌ FALLBACK FINAL
	// =============================

	if strings.TrimSpace(frase) == "" {
		frase = "Não consegui entender o que você quis dizer."
	}

	fmt.Println(frase)

	w.WriteHeader(200)
	w.Write([]byte(frase))
}

func main() {
	http.HandleFunc("/ai/v1/responder", ResponderRotaV1)

	porta := os.Getenv("PORT")

	if porta == "" {
		porta = "3000"
	}

	fmt.Println("Genesis 1.0 rodando na porta:", porta)

	err := http.ListenAndServe(":"+porta, nil)
	if err != nil {
		fmt.Println("Erro ao iniciar servidor:", err)
	}
}
