'use strict';

// Testes do que o app.js monta, sem navegador: ele roda num contexto com o mínimo de página
// que precisa para carregar. Quem chama é o TestPagina, junto com os testes do Go.
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const fonte = readFileSync(path.join(__dirname, '..', '..', 'frontend', 'app.js'), 'utf8');

function pagina() {
  const nunca = () => new Promise(() => {});
  const no = () => ({ dataset: {}, setAttribute() {}, querySelector: () => null });
  const ouvintes = {};
  const contexto = vm.createContext({
    ouvintes,
    document: { getElementById: no, querySelectorAll: () => [], documentElement: no(), addEventListener: (nome, fn) => { ouvintes[nome] = fn; }, hidden: false },
    setInterval() {},
    Date, console,
  });
  contexto.window = {
    matchMedia: () => ({ matches: true, addEventListener() {} }),
    runtime: { EventsOn() {} },
    go: { main: { App: new Proxy({}, { get: () => nunca }) } },
  };
  vm.runInContext(fonte, contexto, { filename: 'app.js' });
  return (codigo) => vm.runInContext(codigo, contexto);
}

const ligado = {
  enabled: true, has_conf: true, state: 'ligado', server: 'US-FREE#57', endpoint: '203.0.113.57:51820',
  mode: 'transmissao', routes: 14, streams: 0, handshake_s: 42, rx: 1024, tx: 2048, autostart: true, version: 'v2.3.0',
};
const saida = { country: 'US', label: 'Estados Unidos (US)', ip: '203.0.113.57', ms: 168, blocked: false };

function painel(status = {}, resto = {}) {
  const js = pagina();
  const app = { version: 'v2.3.0', installed: true, service_running: true, discord: 'Discord', discord_open: [], status: { ...ligado, ...status }, ...resto.app };
  js(`Object.assign(s, ${JSON.stringify({ saida, ...resto, app })})`);
  return js('painel()');
}

test('ligado mostra o país e a voz de fora do túnel', () => {
  const html = painel();
  assert.match(html, /Go Live liberado/);
  assert.match(html, /<b>Estados Unidos<\/b>/);
  assert.match(html, /Voz, imagens e arquivos/);
  assert.doesNotMatch(html, /passando/);
});

test('a transmissão só anda no desenho quando existe', () => {
  assert.match(painel({ streams: 1 }), /caminho tunel passando/);
});

test('servidor que não resolve oferece trocar, e não abrir o Discord', () => {
  for (const html of [
    painel({}, { saida: { ...saida, country: 'BR', label: 'Brasil (BR)', ip: '', blocked: true } }),
    painel({ state: 'sem_resposta', error: 'o servidor não está respondendo' }),
  ]) {
    assert.match(html, /class="principal grande" data-acao="abrir-troca"/);
    assert.doesNotMatch(html, /data-acao="abrir-discord"/);
    assert.doesNotMatch(html, /undefined|> · /);
  }
});

test('desligado não diz que o Go Live está funcionando', () => {
  const html = painel({ state: 'desligado', enabled: false });
  assert.match(html, /Túnel desligado/);
  assert.match(html, /Bloqueado/);
  assert.match(html, /data-acao="ligar"/);
  assert.doesNotMatch(html, /Go Live liberado/);
});

test('serviço antigo não mostra opção que ele não entende', () => {
  const html = painel({ mode: undefined, autostart: undefined });
  assert.doesNotMatch(html, /Pela VPN/);
  assert.doesNotMatch(html, /Iniciar com o Windows/);
  assert.match(html, /Ao clicar no X/);
});

test('validade do arquivo do Proton', () => {
  const js = pagina();
  const em = (dia) => js(`validade(${JSON.stringify(dia)}, new Date(2026, 11, 26, 23, 30))`);
  assert.equal(em(''), '');
  assert.match(em('2027-12-26'), /Vale até 26\/12\/2027/);
  assert.match(em('2027-01-09'), /perto">Vence em 14 dias/);
  assert.match(em('2027-01-10'), /Vale até/);
  assert.match(em('2026-12-27'), /Vence amanhã/);
  assert.match(em('2026-12-26'), /Vence hoje/);
  assert.match(em('2026-12-25'), /Venceu em 25\/12\/2026/);
});

// O nome do servidor vem de um comentário do arquivo .conf, que é baixado da internet.
test('nada do arquivo da VPN vira HTML', () => {
  const ruim = '<img src=x onerror=alert(1)>';
  const arquivo = { path: ruim, name: ruim, server: ruim, endpoint: ruim, modified: ruim, origin: 'downloads' };
  const resto = { candidatos: [arquivo], escolhido: arquivo, erro: ruim, troca: true };
  assert.doesNotMatch(painel({ server: ruim, endpoint: ruim, version: ruim, error: ruim, state: 'erro' }, resto), /<img/);
  assert.doesNotMatch(painel({ server: ruim }, { saida: { country: ruim, label: ruim, ip: ruim, ms: 1 } }), /<img/);

  const js = pagina();
  js(`Object.assign(s, ${JSON.stringify({ ...resto, app: { version: ruim, discord: ruim, discord_open: [ruim] } })})`);
  for (const parte of ['telaInicial()', 'modalTroca()', 'desenharRodape()']) assert.doesNotMatch(js(parte), /<img/, parte);
  js(`s.proton = { ...novoProton('proton'), email: ${JSON.stringify(ruim)}, erro: ${JSON.stringify(ruim)}, etapa: 'paises', paises: [{ code: ${JSON.stringify(ruim)}, label: ${JSON.stringify(ruim)}, melhor: ${JSON.stringify(ruim)}, quantos: 1 }] }`);
  assert.doesNotMatch(js('formProton()'), /<img/);
});

// O painel dizia "Go Live liberado" com o Discord preso na conexão de antes do túnel.
test('Discord fora do túnel não é Go Live liberado', () => {
  const html = painel({ discord_outside: ['Discord Canary'] });
  assert.match(html, /Falta reiniciar o Discord Canary/);
  assert.match(html, /data-acao="reiniciar"/);
  assert.match(html, /Esperando o Discord/);
  assert.doesNotMatch(html, /Go Live liberado/);
});

test('sem registro do Discord, o painel conta que tudo vai pela VPN', () => {
  const html = painel({ effective_mode: 'completo' });
  assert.match(html, /O Discord inteiro<\/b>/);
  assert.match(html, /Ainda não achei o registro/);
  assert.match(html, /data-modo="transmissao" aria-checked="true"/);
});

// Com a verificação do Proton aberta, que leva minutos, os botões da pergunta não faziam nada.
test('fechar funciona no meio de outra ação', async () => {
  const js = pagina();
  js(`desenhar = () => {}; Object.assign(s, { ocupado: 'proton', pedidoFechar: { bandeja: true }, app: {} })`);
  js(`acoes['fechar-cancelar']()`);
  assert.equal(js('s.pedidoFechar'), null);

  js(`s.pedidoFechar = { bandeja: false }; pedidos = 0; window.go = { main: { App: { PararEFechar: async () => { pedidos++; throw 'o serviço não respondeu'; } } } }`);
  const fim = js(`acoes['fechar-parar']()`);
  assert.equal(js('s.desligando'), true);
  await fim;
  assert.equal(js('pedidos'), 1);
  assert.equal(js('s.desligando'), false);
  assert.match(js('modalFechar()'), /O serviço não respondeu/);
});

test('uma janela por cima de cada vez', () => {
  const js = pagina();
  js(`Object.assign(s, { troca: true, pedidoFechar: { bandeja: true } })`);
  assert.doesNotMatch(js('modalFechar() || modalTroca()'), /titulo-troca/);
});

// A página com o login do Proton feito, na escolha do país. Os testes clicam no botão que a
// tela oferece, em vez de chamar uma ação pelo nome, para valer o que a pessoa encontra.
function paisesDoProton({ configurado, falhas = {} }) {
  const js = pagina();
  const app = { version: 'v2.3.0', service_running: configurado, discord: 'Discord', discord_open: [], status: configurado ? ligado : undefined };
  js(`
    desenhar = () => {};
    pedidos = [];
    falhas = ${JSON.stringify(falhas)};
    const pedido = (nome, resposta) => async (...dados) => {
      pedidos.push([nome, ...dados].join(' '));
      if (falhas[nome]) throw new Error(falhas[nome]);
      return resposta;
    };
    window.go = { main: { App: {
      Estado: async () => (${JSON.stringify(app)}),
      ConferirSaida: () => new Promise(() => {}),
      ProtonGerar: pedido('ProtonGerar', { path: 'proton://gerado', name: 'gerado pela sua conta do Proton', server: 'NL-FREE#12', origin: 'proton' }),
      TrocarArquivo: pedido('TrocarArquivo'),
      Ativar: pedido('Ativar'),
      AbrirDiscord: pedido('AbrirDiscord'),
    } } };
    Object.assign(s, { app: ${JSON.stringify(app)}, troca: ${configurado} });
    s.proton = { ...novoProton('proton'), email: 'voce@exemplo.com', etapa: 'paises', pais: 'NL',
      paises: [{ code: 'NL', label: 'Holanda', melhor: 'NL-FREE#12', quantos: 28 }] };
  `);
  const html = () => js(configurado ? 'modalTroca()' : 'telaInicial()');
  return {
    js,
    html,
    pedidos: () => js('pedidos.splice(0).join(", ")'),
    clicarNoPrincipal: () => {
      const botoes = [...html().matchAll(/<button class="principal[^>]*>/g)].map(([b]) => b).filter((b) => !/ disabled/.test(b));
      assert.equal(botoes.length, 1, `um botão só para seguir, e não ${botoes.length}: ${botoes}`);
      return js(`acoes[${JSON.stringify(botoes[0].match(/data-acao="([^"]+)"/)[1])}]()`);
    },
  };
}

// Gerar o arquivo e trocar eram dois botões. Quem clicava no primeiro achava que tinha
// terminado e fechava a tela, com o túnel ainda no servidor de antes.
test('escolher o país no Proton gera o arquivo e já troca, num clique', async () => {
  const p = paisesDoProton({ configurado: true });
  await p.clicarNoPrincipal();
  assert.equal(p.pedidos(), 'ProtonGerar NL, TrocarArquivo proton://gerado');
  assert.equal(p.js('s.troca'), false);
  assert.equal(p.js('s.proton.etapa'), 'login');
});

test('na primeira tela, o mesmo clique gera o arquivo e ativa', async () => {
  const p = paisesDoProton({ configurado: false });
  await p.clicarNoPrincipal();
  assert.equal(p.pedidos(), 'ProtonGerar NL, Ativar proton://gerado true, AbrirDiscord');
  assert.equal(p.js('s.proton.etapa'), 'login');
});

test('arquivo gerado continua à mão quando a troca ou a ativação falha', async () => {
  for (const [configurado, nome] of [[true, 'TrocarArquivo'], [false, 'Ativar']]) {
    const p = paisesDoProton({ configurado, falhas: { [nome]: 'o serviço não respondeu' } });
    await p.clicarNoPrincipal();
    assert.match(p.html(), /O serviço não respondeu/);
    assert.match(p.html(), /opcao escolhida" data-arquivo="proton:\/\/gerado"/);
    p.pedidos();

    p.js('falhas = {}');
    await p.clicarNoPrincipal();
    assert.match(p.pedidos(), new RegExp(`^${nome} proton://gerado`), 'gerou de novo sem precisar');
  }
});

// O Go encerra a sessão do Proton mesmo quando não consegue gerar, e a tela dos países só
// saberia responder que a sessão expirou.
test('sem conseguir gerar, volta ao login com o motivo', async () => {
  for (const configurado of [true, false]) {
    const p = paisesDoProton({ configurado, falhas: { ProtonGerar: 'esse país não tem servidor gratuito' } });
    await p.clicarNoPrincipal();
    assert.equal(p.pedidos(), 'ProtonGerar NL');
    assert.equal(p.html().split('Esse país não tem servidor gratuito').length, 2, 'o motivo aparece uma vez');
    assert.match(p.html(), /data-campo="senha"/);
    assert.match(p.html(), /value="voce@exemplo.com"/);
    assert.equal(p.js('s.troca'), configurado);
  }
});

test('enquanto gera e troca, não dá para voltar nem mudar de aba', async () => {
  for (const configurado of [true, false]) {
    const p = paisesDoProton({ configurado });
    const fim = p.clicarNoPrincipal();
    assert.match(p.html(), /data-acao="proton-cancelar" disabled/);
    assert.match(p.html(), /<select data-campo="pais" disabled/);
    p.js(`ouvintes.click({ target: { closest: (alvo) => alvo === '[data-aba]' ? { dataset: { aba: 'arquivo' } } : null } })`);
    assert.equal(p.js('s.proton.aba'), 'proton');
    await fim;
  }
});

// O Wails entrega o erro do Go como um Error do JavaScript, e virar texto direto punha "Error:"
// na frente de toda mensagem.
test('erro do Go aparece sem o prefixo do JavaScript', async () => {
  const js = pagina();
  const app = { version: 'v2.3.0', service_running: true, discord_open: [], status: ligado };
  js(`
    desenhar = () => {};
    const falha = async () => { throw new Error('o serviço não respondeu'); };
    window.go = { main: { App: { Estado: async () => (${JSON.stringify(app)}), ConferirSaida: falha,
      Desligar: falha, ProtonEntrar: falha, ProtonGerar: falha, SalvarPreferencias: falha, PararEFechar: falha } } };
    s.app = ${JSON.stringify(app)};
  `);
  const limpo = 'o serviço não respondeu';
  await js('acoes.desligar()');
  assert.equal(js('s.erro'), limpo);
  await js('salvarPreferencias({})');
  assert.equal(js('s.erro'), limpo);
  await js(`acoes['fechar-parar']()`);
  assert.equal(js('s.erro'), limpo);
  await js('conferirSaida()');
  assert.equal(js('s.saida.erro'), limpo);
  await js(`acoes['proton-entrar']()`);
  assert.equal(js('s.proton.erro'), limpo);
  js(`s.proton = { ...novoProton('proton'), etapa: 'paises' }`);
  await js('acoes.trocar()');
  assert.equal(js('s.proton.erro'), limpo);
  js(`window.go.main.App.Estado = falha`);
  js(`s.erro = ''`);
  await js('atualizar()');
  assert.equal(js('s.erro'), limpo);
});

// Na volta de uma suspensão a internet demora uns segundos, e o erro da primeira conferência
// ficava um minuto inteiro na tela, com o túnel funcionando.
test('conferência que falhou é repetida logo', async () => {
  const js = pagina();
  js(`
    desenhar = () => {};
    pedidos = 0;
    window.go = { main: { App: { Estado: async () => ({ service_running: true, status: ${JSON.stringify(ligado)} }), ConferirSaida: () => { pedidos++; return new Promise(() => {}); } } } };
  `);
  const pedidos = async (resposta, segundos) => {
    js(`pedidos = 0; s.saida = ${JSON.stringify(resposta)}; s.conferidoEm = Date.now() - ${segundos * 1000}`);
    await js('atualizar()');
    return js('pedidos');
  };
  assert.equal(await pedidos({ erro: 'sem internet' }, 16), 1);
  assert.equal(await pedidos({ erro: 'sem internet' }, 5), 0);
  assert.equal(await pedidos({ erro: 'sem internet' }, 16), 1);
  js(`pedidos = 0; s.conferidoEm = s.conferindo = Date.now() - 16000`);
  await js('atualizar()');
  assert.equal(js('pedidos'), 0, 'atropelou a conferência em andamento');
  assert.equal(await pedidos(saida, 16), 0);
  assert.equal(await pedidos(saida, 61), 1);
});
