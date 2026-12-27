'use strict';

// O que a página pede ao Go, respondido com dados inventados. Os nomes, endereços e números
// daqui não são de ninguém. As opções vão no endereço:
//
//   tela=inicio|painel          primeira tela ou painel
//   estado=ligado|conectando|sem_resposta|desligado|erro
//   modo=transmissao|completo   transmissoes=N
//   saida=us|br|erro|esperando  o que o Discord vê
//   validade=dias               quanto falta para o arquivo do Proton vencer
//   tema=claro|escuro           versao=v9.9.9 mostra o aviso de versão nova
//   servico=antigo|parado       erro=texto
//   discord=aberto|fora         fora: conectado antes do túnel, precisa reiniciar
//   registro=falta              sem registro do Discord, tudo vai pela VPN
//   gerar=erro                  o Proton não gera o arquivo
//   troca=erro                  o serviço não aceita o arquivo
//   abrir=troca|proton|codigo|paises|verificacao|fechar|desligando|remover
(() => {
  const q = new URLSearchParams(location.search);
  const op = (nome, padrao) => q.get(nome) ?? padrao;
  const espera = (valor, ms = 0) => new Promise((ok) => setTimeout(() => ok(valor), ms));

  const daqui = (dias) => new Date(Date.now() + dias * 864e5).toISOString().slice(0, 10);
  let estado = op('estado', 'ligado');
  let modo = op('modo', 'transmissao');
  let inicia = true;
  let servidor = 'US-FREE#57';
  let prefs = { tema: op('tema', 'sistema'), abrir_discord: true, ao_fechar: 'perguntar' };
  const erros = {
    sem_resposta: 'o servidor da VPN não está respondendo. O Discord continua funcionando, sem Go Live, e o túnel volta sozinho quando o servidor responder',
    erro: 'não consegui criar o adaptador de rede do túnel: acesso negado',
  };

  const app = () => {
    const painel = op('tela', 'inicio') === 'painel';
    const parado = op('servico') === 'parado';
    return {
      version: 'v2.3.0',
      installed: painel,
      service_running: painel && !parado,
      needs_update: op('servico') === 'antigo',
      discord_open: op('discord') ? ['Discord Canary'] : [],
      discord: 'Discord',
      error: '',
      status: painel && !parado ? {
        version: op('servico') === 'antigo' ? 'v2.2.0' : 'v2.3.0',
        enabled: estado !== 'desligado',
        has_conf: true,
        state: estado,
        discord_outside: op('discord') === 'fora' ? ['Discord Canary'] : undefined,
        effective_mode: op('registro') === 'falta' ? 'completo' : undefined,
        error: q.get('erro') ?? erros[estado] ?? '',
        server: servidor,
        endpoint: '203.0.113.57:51820',
        mode: modo,
        expires: q.has('validade') ? daqui(Number(q.get('validade'))) : '',
        routes: estado === 'ligado' ? 14 : 0,
        streams: Number(op('transmissoes', 0)),
        handshake_s: estado === 'ligado' ? 42 : -1,
        rx: 48_300_000,
        tx: 312_000_000,
        autostart: inicia,
      } : undefined,
    };
  };

  const arquivo = {
    path: 'C:\\Users\\voce\\Downloads\\wg-US-FREE-57.conf', name: 'wg-US-FREE-57.conf',
    server: 'US-FREE#57', endpoint: '203.0.113.57:51820', modified: '26/12 15:04', origin: 'downloads',
  };
  const paises = [
    { code: 'US', label: 'Estados Unidos', melhor: 'US-FREE#57', quantos: 41 },
    { code: 'NL', label: 'Holanda', melhor: 'NL-FREE#12', quantos: 28 },
    { code: 'JP', label: 'Japão', melhor: 'JP-FREE#3', quantos: 9 },
  ];

  let gerado = '';
  const usar = (caminho) => {
    if (q.has('troca')) throw new Error('o serviço do túnel não respondeu');
    servidor = caminho === 'proton://gerado' ? gerado : arquivo.server;
  };

  window.go = { main: { App: {
    Estado: () => espera(app()),
    Preferencias: () => espera({ ...prefs }),
    SalvarPreferencias: (novas) => { prefs = { ...novas }; return espera({ ...prefs }); },
    Candidatos: () => espera(op('arquivos') === 'nenhum' ? [] : [{ ...arquivo }]),
    EscolherArquivo: () => espera({ ...arquivo }),
    ConferirSaida: () => {
      switch (op('saida', 'us')) {
        case 'br': return espera({ country: 'BR', label: 'Brasil (BR)', ip: '', ms: 31, blocked: true });
        case 'erro': return Promise.reject(new Error('a resposta demorou demais, a conexão pode estar instável'));
        case 'esperando': return new Promise(() => {});
      }
      return espera({ country: 'US', label: 'Estados Unidos (US)', ip: '203.0.113.57', ms: 168, blocked: false });
    },
    Ligar: () => { estado = 'conectando'; setTimeout(() => { estado = 'ligado'; }, 2500); return espera(app(), 400); },
    Desligar: () => { estado = 'desligado'; return espera(app(), 400); },
    TrocarModo: (novo) => { modo = novo; return espera(app(), 200); },
    IniciarComWindows: (ligar) => { inicia = ligar; return espera(app(), 200); },
    Ativar: async (caminho) => { await espera(null, 900); usar(caminho); q.set('tela', 'painel'); return app(); },
    TrocarArquivo: async (caminho) => { await espera(null, 600); usar(caminho); return app(); },
    Atualizar: () => { q.delete('servico'); return espera(app(), 900); },
    AbrirDiscord: () => espera('Discord', 300),
    ReiniciarDiscord: () => { q.delete('discord'); return espera(['Discord Canary'], 1200); },
    VersaoNova: () => espera(op('versao', '')),
    ProtonEntrar: ({ codigo }) => espera(codigo ? { etapa: 'paises', paises } : { etapa: 'codigo' }, 700),
    ProtonGerar: (codigo) => {
      if (op('gerar') === 'erro') return Promise.reject(new Error('esse país não tem servidor gratuito disponível agora'));
      gerado = (paises.find((p) => p.code === codigo) ?? paises[0]).melhor;
      return espera({ ...arquivo, path: 'proton://gerado', name: 'gerado pela sua conta do Proton', server: gerado, origin: 'proton', modified: 'agora' }, 900);
    },
    ProtonCancelar: () => espera(),
    PararEFechar: () => espera(null, 900),
    FecharParaBandeja: () => espera(),
    Desinstalar: () => espera(),
    AbrirProton: () => espera(), AbrirAjuda: () => espera(), AbrirRelease: () => espera(), AbrirCadastroProton: () => espera(),
  } } };

  const ouvintes = {};
  window.runtime = { EventsOn: (nome, fn) => { ouvintes[nome] = fn; } };
  window.previa = { emitir: (nome, ...dados) => ouvintes[nome]?.(...dados) };

  // Abre a parte pedida depois de a página terminar de carregar, pelos mesmos botões que a
  // pessoa usaria.
  const clicar = (seletor) => document.querySelector(seletor)?.click();
  const passos = {
    troca: () => clicar('[data-acao="abrir-troca"]'),
    proton: () => clicar('[data-aba="proton"]'),
    codigo: () => { clicar('[data-aba="proton"]'); clicar('[data-acao="proton-entrar"]'); },
    verificacao: () => { clicar('[data-aba="proton"]'); window.previa.emitir('proton-verificacao'); },
    fechar: () => window.previa.emitir('pedido-fechar', true),
    desligando: () => window.previa.emitir('desligando'),
    remover: () => clicar('[data-acao="pedir-remocao"]'),
    paises: async () => {
      passos.codigo();
      await espera(null, 1000);
      const campo = document.querySelector('[data-campo="codigo"]');
      campo.value = '123456';
      campo.dispatchEvent(new Event('input', { bubbles: true }));
      clicar('[data-acao="proton-entrar"]');
    },
  };
  window.addEventListener('load', () => setTimeout(() => passos[op('abrir')]?.(), 300));
})();
