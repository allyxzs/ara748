package main

// Pipeline fictício fixo da demo (referência 2026-12-16).

func jobDemo(nome, lock, comando string, mib int64, dur, minuto int) Job {
	return Job{
		Nome: nome,
		Entradas: []Entrada{
			{Nome: "lockfile", Hash: lock},
			{Nome: "config-ci", Hash: "c0ffee01"},
		},
		Comando:      comando,
		Ambiente:     map[string]string{"SO": "ubuntu-24.04", "runtime": "1.22"},
		TamanhoBytes: mib << 20,
		DuracaoSeg:   dur,
		Minuto:       minuto,
	}
}

func ConfigDemo() Config {
	deps := func(minuto int) Job {
		return jobDemo("instalar-deps", "lock-v42", "instalar --congelado", 480, 95, minuto)
	}
	build := func(minuto int) Job {
		return jobDemo("compilar", "lock-v42", "compilar --release", 260, 140, minuto)
	}
	testes := func(minuto int) Job {
		return jobDemo("testes", "lock-v42", "testar --tudo", 90, 210, minuto)
	}
	// lockfile novo: a chave de instalar-deps muda, o resto reaproveita
	depsNovo := jobDemo("instalar-deps", "lock-v43", "instalar --congelado", 495, 98, 150)
	// imagem grande despeja os escaninhos mais antigos (LRU)
	imagem := jobDemo("imagem-docker", "lock-v43", "docker build .", 900, 180, 165)
	return Config{
		CapacidadeBytes: 1536 << 20, // 1,5 GiB de escaninhos
		TTLMin:          240,
		Jobs: []Job{
			deps(0), build(3), testes(6), // pipeline frio: 3 misses
			deps(40), build(42), testes(45), // mesmo código: 3 hits
			depsNovo,          // lockfile mudou: miss só dele
			build(153),        // build não depende do lock novo nesta simulação
			imagem,            // 900 MiB: despeja LRU
			testes(170),       // pode ter sido despejado
			deps(400),         // TTL de 240 min venceu: expirado
		},
	}
}

func RelatorioDemo() Relatorio { return Simular(ConfigDemo()) }
