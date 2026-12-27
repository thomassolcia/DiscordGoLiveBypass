'use strict';

// Cada função de window.go.main.App é um método do App em Go. Elas devolvem promessas, e
// um erro do lado do Go chega aqui como rejeição com o texto da mensagem.
const go = () => window.go.main.App;

const tela = document.getElementById('tela');
const rodape = document.getElementById('rodape');

const s = {
  app: null,
  prefs: { tema: 'sistema', abrir_discord: true },
  candidatos: [],
  escolhido: null,
  saida: null,
  conferidoEm: 0,
  conferindo: 0,
  ocupado: '',
  erro: '',
  versaoNova: '',
  confirmandoRemocao: false,
  troca: false,
  pedidoFechar: null,
  lembrarFechar: false,
  modoTrocadoEm: 0,
  iniciarComWindows: true,
  desligando: false,
  proton: novoProton(),
};

// Estado do login no Proton. A senha só existe aqui enquanto o login não termina.
function novoProton(aba = 'arquivo') {
  return { aba, etapa: 'login', email: '', senha: '', codigo: '', paises: [], pais: '', erro: '' };
}

const sobreposicao = document.getElementById('sobreposicao');

// Ícones desenhados à mão, no estilo de traço fino, para não depender de nada de fora.
const icones = {
  check: '<path d="M20 6 9 17l-5-5"/>',
  power: '<path d="M12 3v9"/><path d="M18.4 6.6a9 9 0 1 1-12.8 0"/>',
  alerta: '<path d="M12 9v4"/><path d="M12 17h.01"/><path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/>',
  gira: '<path d="M21 12a9 9 0 1 1-6.2-8.6"/>',
  play: '<path d="M8 5.5v13l10.5-6.5z"/>',
  arquivo: '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/>',
  soltar: '<path d="M12 15V4"/><path d="m7 9 5-5 5 5"/><path d="M5 15v3a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-3"/>',
  escudo: '<path d="M12 3 5 6v6c0 4.4 3 7.6 7 9 4-1.4 7-4.6 7-9V6z"/>',
  sistema: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/>',
  claro: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  escuro: '<path d="M20.5 14.5A8.5 8.5 0 1 1 9.5 3.5a7 7 0 0 0 11 11z"/>',
  externo: '<path d="M14 4h6v6"/><path d="M10 14 20 4"/><path d="M19 13v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1h6"/>',
  recarregar: '<path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/>',
  trocar: '<path d="m16 3 4 4-4 4"/><path d="M20 7H4"/><path d="m8 21-4-4 4-4"/><path d="M4 17h16"/>',
};

function icone(nome, preenchido = false) {
  return preenchido
    ? `<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">${icones[nome]}</svg>`
    : `<svg class="traco" viewBox="0 0 24 24" aria-hidden="true">${icones[nome]}</svg>`;
}

function esc(texto) {
  return String(texto ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  })[c]);
}

// O Wails entrega o erro do Go dentro de um Error, que vira texto com "Error:" na frente.
function motivo(e) {
  return e?.message || String(e);
}

// O texto de erro vem do Go em minúscula, porque também aparece no meio de outras frases.
function frase(texto) {
  const t = String(texto ?? '').trim();
  return t ? t[0].toUpperCase() + t.slice(1) : '';
}

function bytes(n) {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`;
  if (n < 1024 * 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`;
  return `${(n / 1024 / 1024 / 1024).toFixed(2)} GB`;
}

// Tema ---------------------------------------------------------------------------------

const escuroDoSistema = window.matchMedia('(prefers-color-scheme: dark)');

function aplicarTema() {
  const escolhido = s.prefs.tema;
  const efetivo = escolhido === 'sistema' ? (escuroDoSistema.matches ? 'escuro' : 'claro') : escolhido;
  document.documentElement.dataset.theme = efetivo;
  for (const botao of document.querySelectorAll('[data-tema]')) {
    botao.setAttribute('role', 'radio');
    botao.setAttribute('aria-checked', String(botao.dataset.tema === escolhido));
    if (!botao.innerHTML) botao.innerHTML = icone(botao.dataset.tema);
  }
}

escuroDoSistema.addEventListener('change', aplicarTema);

async function salvarPreferencias(mudanca) {
  s.prefs = { ...s.prefs, ...mudanca };
  aplicarTema();
  desenhar();
  try {
    s.prefs = await go().SalvarPreferencias(s.prefs);
  } catch (e) {
    s.erro = motivo(e);
  }
  aplicarTema();
  desenhar();
}

// Estado --------------------------------------------------------------------------------

function configurado() {
  return Boolean(s.app?.service_running && s.app.status?.has_conf);
}

async function atualizar() {
  try {
    s.app = await go().Estado();
  } catch (e) {
    s.erro = motivo(e);
  }
  const st = s.app?.status;
  if (st?.state === 'ligado') {
    // Escondida na bandeja, a janela continua sabendo do túnel, mas não precisa perguntar ao
    // Discord de onde ele a vê.
    // Um erro costuma ser a internet ainda voltando, como na saída de uma suspensão, e não
    // precisa ficar um minuto na tela. Só não atropela uma conferência ainda em andamento.
    const prazo = s.saida?.erro && s.conferindo !== s.conferidoEm ? 10000 : 60000;
    if (!document.hidden && Date.now() - s.conferidoEm > prazo) conferirSaida();
  } else {
    s.saida = null;
    s.conferidoEm = 0;
  }
  desenhar();
}

async function conferirSaida() {
  const pedido = Date.now();
  s.conferidoEm = pedido;
  s.conferindo = pedido;
  let saida;
  try {
    saida = await go().ConferirSaida();
  } catch (e) {
    saida = { erro: motivo(e) };
  }
  if (s.conferindo === pedido) s.conferindo = 0;
  // Resposta de antes de o túnel desligar, ou de o servidor mudar, já não vale.
  if (s.conferidoEm !== pedido) return;
  s.saida = saida;
  desenhar();
}

async function acao(nome, fn) {
  if (s.ocupado) return;
  s.ocupado = nome;
  s.erro = '';
  desenhar();
  try {
    await fn();
  } catch (e) {
    s.erro = motivo(e);
  }
  s.ocupado = '';
  await atualizar();
}

// Com o túnel recém-ligado: um Discord fechado é aberto, se a pessoa quiser, e um Discord
// que já estava aberto ganha o aviso para reiniciar. Fechar sozinho poderia derrubar uma call.
// Um Discord já aberto fica como está: se ele não entrar no túnel, o serviço percebe e o
// painel pede para reiniciar.
async function depoisDeLigar(discordAberto) {
  if (!discordAberto && s.prefs.abrir_discord) await go().AbrirDiscord().catch(() => {});
}

// Com o túnel já configurado, um arquivo escolhido ou arrastado abre a troca de servidor.
function escolher(info) {
  if (!info || !info.path) return;
  if (configurado() && !s.troca) {
    s.troca = true;
    s.proton = novoProton();
  }
  s.escolhido = info;
  desenhar();
}

async function carregarCandidatos() {
  try {
    s.candidatos = await go().Candidatos();
    if (!s.escolhido && s.candidatos.length && !configurado()) s.escolhido = s.candidatos[0];
  } catch (e) {
    s.candidatos = [];
  }
  desenhar();
}

// Pedaços da tela -------------------------------------------------------------------------

function avisos() {
  const app = s.app;
  let html = '';
  // Com uma janela aberta por cima, o erro aparece dentro dela, onde a pessoa está olhando.
  if (s.erro && !s.troca && !s.pedidoFechar) html += faixaErro(s.erro, 'erro');
  if (app?.error) html += faixaErro(app.error, 'erro-servico');
  if (app?.installed && !app.service_running) {
    html += `<div class="faixa atencao" data-chave="parado"><span>O serviço do túnel está instalado, mas parado.</span>
      <button data-acao="consertar" ${s.ocupado ? 'disabled' : ''}>Consertar</button></div>`;
  }
  if (app?.needs_update) {
    html += `<div class="faixa info" data-chave="atualizar"><span>Esta janela é da versão ${esc(app.version)} e o serviço instalado é da ${esc(app.status.version)}.</span>
      <button data-acao="atualizar" ${s.ocupado ? 'disabled' : ''}>${s.ocupado === 'atualizar' ? 'Atualizando…' : 'Atualizar'}</button></div>`;
  }
  if (s.versaoNova) {
    html += `<div class="faixa info" data-chave="versao"><span>Saiu a versão ${esc(s.versaoNova)}.</span>
      <button data-acao="baixar">${icone('externo')} Baixar</button></div>`;
  }
  return html;
}

function faixaErro(texto, chave) {
  return `<div class="faixa erro" data-chave="${chave}"><span>${esc(frase(texto))}</span></div>`;
}

function zonaSoltar(texto) {
  return `<div class="soltar" style="--wails-drop-target: drop">
      <span class="icone">${icone('soltar')}</span>
      <span class="textos">${texto}</span>
      <button data-acao="escolher">${icone('arquivo')} Escolher</button>
    </div>`;
}

function listaArquivos() {
  const itens = [...s.candidatos];
  if (s.escolhido && !itens.some((c) => c.path === s.escolhido.path)) itens.unshift(s.escolhido);
  if (!itens.length) return '';

  let html = '<div class="opcoes">';
  for (const c of itens) {
    if (c.error) continue;
    const origem = c.origin === '2.0' ? 'guardado pela versão 2.0'
      : c.origin === 'downloads' ? `nos Downloads, ${esc(c.modified)}` : esc(c.modified);
    const marcado = s.escolhido?.path === c.path ? 'escolhida' : '';
    html += `<button class="opcao ${marcado}" data-arquivo="${esc(c.path)}">
        <span class="marcador"></span>
        <span class="textos"><b>${esc(c.server || c.name)}</b><small>${esc(c.name)} · ${origem}</small></span>
      </button>`;
  }
  return html + '</div>';
}

function abasArquivo() {
  const aba = s.proton.aba;
  return `<div class="abas" role="tablist">
      <button role="tab" data-aba="arquivo" aria-selected="${aba === 'arquivo'}">Tenho o arquivo .conf</button>
      <button role="tab" data-aba="proton" aria-selected="${aba === 'proton'}">Entrar com o Proton</button>
    </div>`;
}

function formProton() {
  const p = s.proton;
  const ocupado = s.ocupado === 'proton';
  const erro = p.erro ? faixaErro(p.erro, 'erro-proton') : '';

  if (p.etapa === 'verificacao') {
    return `<div class="esperando" data-chave="proton-verificacao">${icone('gira')}<span>O Proton pediu uma verificação de segurança. Resolva na janela que abriu: ela fecha sozinha quando terminar.</span></div>`;
  }

  if (p.etapa === 'codigo') {
    return `<div class="formulario" data-chave="proton-codigo">${erro}
        <label class="campo"><span>Código de verificação em duas etapas</span>
          <input class="codigo" data-campo="codigo" inputmode="numeric" maxlength="7" autocomplete="one-time-code" value="${esc(p.codigo)}" placeholder="000000"></label>
        <div class="linha-acoes">
          <button class="link" data-acao="proton-cancelar">Voltar</button>
          <button class="principal" data-acao="proton-entrar" ${ocupado ? 'disabled' : ''}>${ocupado ? 'Conferindo…' : 'Confirmar'}</button>
        </div>
      </div>`;
  }

  if (p.etapa === 'paises') {
    const automatico = p.paises.length ? `Automático: ${p.paises[0].melhor}, o melhor agora` : 'Automático';
    const opcoes = p.paises.map((pais) => `<option value="${esc(pais.code)}" ${p.pais === pais.code ? 'selected' : ''}>
        ${esc(pais.label)} · ${pais.quantos} ${pais.quantos === 1 ? 'servidor' : 'servidores'}</option>`).join('');
    return `<div class="formulario" data-chave="proton-paises">${erro}
        <label class="campo"><span>Servidor gratuito</span>
          <select data-campo="pais" ${s.ocupado ? 'disabled' : ''}><option value="" ${p.pais === '' ? 'selected' : ''}>${esc(automatico)}</option>${opcoes}</select></label>
        <div class="linha-acoes">
          <button class="link" data-acao="proton-cancelar" ${s.ocupado ? 'disabled' : ''}>Voltar</button>
        </div>
      </div>`;
  }

  return `<div class="formulario" data-chave="proton-login">${erro}
      <label class="campo"><span>E-mail da conta do Proton</span>
        <input type="email" data-campo="email" autocomplete="username" value="${esc(p.email)}"></label>
      <label class="campo"><span>Senha</span>
        <input type="password" data-campo="senha" autocomplete="current-password" value="${esc(p.senha)}"></label>
      <button class="principal largo" data-acao="proton-entrar" ${ocupado ? 'disabled' : ''}>${ocupado ? 'Entrando…' : 'Entrar'}</button>
      <p class="pequeno">A senha não fica gravada. Não tem conta? <button class="link pequeno" data-acao="proton-criar">Crie uma grátis</button></p>
    </div>`;
}

// A escolha do arquivo é a mesma na primeira tela e na troca de servidor. A área tem altura
// fixa para nada pular quando a pessoa troca de aba ou avança no login.
function escolhaArquivo(textoSoltar) {
  const aba = s.proton.aba;
  return `${abasArquivo()}
    <div class="escolha" data-chave="escolha-${aba}">
      ${aba === 'proton' ? formProton() : `
        ${listaArquivos()}
        ${s.escolhido?.error ? faixaErro(s.escolhido.error, 'erro-arquivo') : ''}
        ${zonaSoltar(textoSoltar)}`}
    </div>`;
}

// O desenho do caminho é o que explica o programa: o que sai pela VPN e o que continua na
// conexão da pessoa. A primeira tela usa o mesmo desenho, com um exemplo.
function caminho({ classe, origem, detalhe, meio = '', destino, info = '' }) {
  return `<div class="caminho ${classe}">
      <span class="ponta"><b>${origem}</b><small>${detalhe}</small></span>
      <span class="trilho"><i></i>${meio ? `<span class="meio">${meio}</span>` : ''}<i></i></span>
      <span class="ponta destino"><b>${destino}</b><small>${info}</small></span>
    </div>`;
}

function caminhoDireto(origem) {
  return caminho({ classe: 'direto', origem, detalhe: 'e o resto do computador', destino: 'Sua conexão', info: 'sem atraso a mais' });
}

// Sem registro do Discord para ler, o serviço leva tudo pela VPN mesmo com o outro modo escolhido.
const modoEmUso = (st) => st.effective_mode || st.mode;

function caminhos(st, saida) {
  const completo = modoEmUso(st) === 'completo';
  const tunel = {
    classe: 'tunel',
    origem: completo ? 'O Discord inteiro' : 'Go Live',
    detalhe: completo ? 'voz, câmera e transmissão' : 'e o texto das mensagens',
    meio: `${icone('escudo')} ${esc(st.server || 'VPN')}`,
    destino: 'Fora do Brasil',
  };
  switch (st.state) {
    case 'ligado':
      if (!saida) {
        tunel.destino = 'Conferindo…';
        tunel.info = 'o país que o Discord vê';
      } else if (saida.erro) {
        tunel.destino = 'Não deu para conferir';
        tunel.info = esc(saida.erro);
      } else {
        tunel.destino = esc(saida.label.replace(/ \(\w+\)$/, ''));
        tunel.info = `${saida.ip ? `${esc(saida.ip)} · ` : ''}${saida.ms} ms`;
        if (saida.blocked) tunel.classe = 'tunel falho';
      }
      if (st.discord_outside?.length && !saida?.blocked) {
        tunel.classe = 'tunel abrindo';
        tunel.destino = 'Esperando o Discord';
        tunel.info = 'ele entra quando reiniciar';
      }
      if (st.streams > 0) tunel.classe += ' passando';
      break;
    case 'conectando':
      tunel.classe = 'tunel abrindo';
      tunel.destino = 'Conectando…';
      tunel.info = 'esperando o servidor';
      break;
    case 'desligado':
      tunel.classe = 'tunel fechado';
      tunel.destino = 'Bloqueado';
      tunel.info = 'o Discord vê o Brasil';
      break;
    default:
      tunel.classe = 'tunel falho fechado';
      tunel.destino = 'Parado';
      tunel.info = 'o Go Live fica bloqueado';
  }
  return `<div class="caminhos">
      ${caminho(tunel)}
      ${caminhoDireto(completo ? 'Jogos e navegador' : 'Voz, imagens e arquivos')}
    </div>`;
}

function marcar(atributos, ligado, texto) {
  return `<label class="marcar"><input type="checkbox" ${atributos} ${ligado ? 'checked' : ''}><span>${texto}</span></label>`;
}

// Na aba do Proton, o arquivo marcado na outra aba não é o que a pessoa está olhando: ali o
// que vale é o país, e o arquivo nasce no mesmo clique que o usa.
function prontoParaUsar() {
  if (s.proton.aba === 'proton') return s.proton.etapa === 'paises';
  return Boolean(s.escolhido && !s.escolhido.error);
}

function telaInicial() {
  const pronto = prontoParaUsar();
  const ativando = s.ocupado === 'ativar';

  return `${avisos()}
    <div class="inicio" data-chave="inicio">
      <section class="apresentacao">
        <h1>Seu Go Live de volta no Discord</h1>
        <p>Só a transmissão sai do Brasil, por uma VPN gratuita. A voz da chamada, o jogo e o resto do computador continuam na sua conexão.</p>
        <div class="cartao exemplo"><div class="caminhos">
          ${caminho({ classe: 'tunel', origem: 'Go Live', detalhe: 'e o texto das mensagens', meio: `${icone('escudo')} VPN`, destino: 'Fora do Brasil', info: 'Go Live liberado' })}
          ${caminhoDireto('Voz da chamada')}
        </div></div>
        <div class="dica">
          <h2>Ainda não tem o arquivo da VPN?</h2>
          <ol>
            <li>Crie uma conta gratuita no <b>Proton VPN</b>.</li>
            <li>Em <b>Downloads</b>, vá até <b>WireGuard configuration</b>.</li>
            <li>Escolha <b>Windows</b> e um servidor gratuito fora do Brasil.</li>
            <li>Clique em <b>Create</b> e baixe. Ele aparece aqui sozinho.</li>
          </ol>
          <button class="link" data-acao="proton">${icone('externo')} Abrir a página do Proton</button>
        </div>
      </section>

      <section class="cartao passos">
        <h2>Escolha o arquivo da VPN</h2>
        ${escolhaArquivo('Arraste o arquivo <b>.conf</b> para cá')}
        <div class="fecho">
          ${marcar('data-pref="abrir_discord"', s.prefs.abrir_discord, `Abrir o ${esc(s.app?.discord || 'Discord')} quando o túnel ligar`)}
          ${marcar('data-iniciar', s.iniciarComWindows, 'Iniciar com o Windows, com o ícone perto do relógio')}
          <button class="principal grande largo" data-acao="ativar" ${pronto && !s.ocupado ? '' : 'disabled'}>${ativando ? 'Ativando…' : 'Ativar o Go Live'}</button>
          <p class="nota">${s.app?.service_running ? 'O serviço do túnel já está instalado.' : 'O Windows pede permissão de administrador uma única vez.'}</p>
        </div>
      </section>
    </div>`;
}

// O que dizer de cada estado. O detalhe já vem pronto para a página.
function resumoEstado(st) {
  const fora = st.discord_outside || [];

  switch (st.state) {
    case 'ligado':
      if (s.saida?.blocked) {
        return { classe: 'alerta', simbolo: 'alerta', titulo: 'O Discord ainda vê o Brasil', trocar: true,
          detalhe: 'Este servidor não tirou você do Brasil. Troque por outro.' };
      }
      if (fora.length) {
        const nome = fora.length === 1 ? fora[0] : 'Discord';
        return { classe: 'alerta', simbolo: 'recarregar', titulo: `Falta reiniciar o ${esc(nome)}`, reiniciar: nome,
          detalhe: 'Ele já estava conectado antes do túnel e continua sem Go Live.' };
      }
      return { classe: 'ok', simbolo: 'check', titulo: 'Go Live liberado',
        detalhe: Date.now() - s.modoTrocadoEm < 120000
          ? '<span class="atencao-texto">Modo trocado. Saia e entre de novo na chamada para valer.</span>'
          : st.streams > 0 ? 'Tem transmissão passando pelo túnel agora.' : 'Abra o Discord e transmita como antes.' };
    case 'conectando':
      return { classe: 'espera', simbolo: 'gira', titulo: 'Conectando…', detalhe: 'Leva alguns segundos.' };
    case 'desligado':
      return { classe: 'desligado', simbolo: 'power', titulo: 'Túnel desligado', detalhe: 'O Discord funciona pela sua conexão, sem Go Live.' };
    case 'sem_resposta':
      return { classe: 'alerta', simbolo: 'alerta', titulo: 'Servidor sem resposta', trocar: true, detalhe: esc(frase(st.error)) };
  }
  return { classe: 'ruim', simbolo: 'alerta', titulo: 'Algo deu errado', detalhe: esc(frase(st.error)) };
}

function cartaoEstado(st) {
  const r = resumoEstado(st);
  const ocupado = s.ocupado ? 'disabled' : '';
  let botoes = '';
  if (!st.enabled) {
    botoes = `<button class="principal grande" data-acao="ligar" ${ocupado}>${icone('power')} ${s.ocupado === 'ligar' ? 'Ligando…' : 'Ligar o túnel'}</button>`;
  } else {
    if (r.reiniciar) {
      botoes = `<button class="principal grande" data-acao="reiniciar" ${ocupado}>${icone('recarregar')} ${s.ocupado === 'reiniciar' ? 'Reiniciando…' : `Reiniciar o ${esc(r.reiniciar)}`}</button>`;
    } else if (r.trocar) {
      botoes = `<button class="principal grande" data-acao="abrir-troca" ${ocupado}>${icone('trocar')} Trocar de servidor</button>`;
    } else if (s.app.discord) {
      botoes = `<button class="principal grande" data-acao="abrir-discord" ${ocupado}>${icone('play', true)} Abrir o ${esc(s.app.discord)}</button>`;
    }
    botoes += `<button class="grande" data-acao="desligar" ${ocupado}>${icone('power')} ${s.ocupado === 'desligar' ? 'Desligando…' : 'Desligar'}</button>`;
  }
  return `<section class="cartao estado ${r.classe}">
      <div class="topo">
        <span class="selo">${icone(r.simbolo)}</span>
        <div class="textos" role="status"><h1>${r.titulo}</h1><p>${r.detalhe}</p></div>
        <div class="acoes">${botoes}</div>
      </div>
      ${caminhos(st, s.saida)}
    </section>`;
}

const textoFechar = { perguntar: 'Perguntar', bandeja: 'Ir para a bandeja', parar: 'Desligar e fechar' };

function ajuste(titulo, texto, controle, comoRotulo = false) {
  const tag = comoRotulo ? 'label' : 'div';
  return `<${tag} class="ajuste" data-chave="${esc(titulo)}">
      <span class="textos"><b>${titulo}</b><small>${texto}</small></span>
      ${controle}
    </${tag}>`;
}

function interruptor(atributos, ligado) {
  return `<input type="checkbox" role="switch" class="chave" ${atributos} ${ligado ? 'checked' : ''}>`;
}

// As escolhas que mudam o que roda no computador ficam à vista, para a pessoa saber delas sem
// procurar. Um serviço de antes da 2.2 não diz o modo, e um de antes da 2.3 não diz se inicia
// com o Windows: a linha que ele não sabe responder some.
function cartaoConfig(st) {
  const ocupado = s.ocupado ? 'disabled' : '';
  const nome = esc(s.app.discord || 'Discord');
  const completo = st.mode === 'completo';
  let linhas = '';
  if (st.mode) {
    linhas += ajuste('Pela VPN', modoEmUso(st) !== st.mode
      ? 'Ainda não achei o registro do Discord nesta conta. Até ele aparecer, tudo vai pela VPN.'
      : completo
      ? 'A câmera funciona, mas a voz atrasa mais.'
      : 'Voz sem atraso, mas a câmera não abre para quem assiste.', `<span class="segmentos" role="radiogroup" aria-label="Pela VPN">
        <button role="radio" data-modo="transmissao" aria-checked="${!completo}" ${ocupado}>Só o Go Live</button>
        <button role="radio" data-modo="completo" aria-checked="${completo}" ${ocupado}>O Discord inteiro</button>
      </span>`);
  }
  if (st.autostart !== undefined) {
    linhas += ajuste('Iniciar com o Windows', st.autostart
      ? 'O túnel liga junto, com o ícone perto do relógio.'
      : 'Nada do programa roda até você abri-lo.', interruptor(`data-autostart ${ocupado}`, st.autostart), true);
  }
  linhas += ajuste(`Abrir o ${nome} ao ligar o túnel`, 'Se ele ainda não estiver aberto.',
    interruptor('data-pref="abrir_discord"', s.prefs.abrir_discord), true);
  linhas += ajuste('Ao clicar no X', 'Minimizar sempre leva para perto do relógio.',
    `<select data-pref="ao_fechar" aria-label="Ao clicar no X">${Object.entries(textoFechar).map(([valor, texto]) =>
      `<option value="${valor}" ${s.prefs.ao_fechar === valor ? 'selected' : ''}>${texto}</option>`).join('')}</select>`);
  return `<section class="cartao" data-chave="cartao-config"><h2>Configurações</h2>${linhas}</section>`;
}

// Só o arquivo gerado pela conta do Proton diz até quando vale.
function validade(expira, agora = new Date()) {
  if (!expira) return '';
  const [ano, mes, dia] = expira.split('-').map(Number);
  const hoje = new Date(agora.getFullYear(), agora.getMonth(), agora.getDate());
  const dias = Math.round((new Date(ano, mes - 1, dia) - hoje) / 864e5);
  const data = `${String(dia).padStart(2, '0')}/${String(mes).padStart(2, '0')}/${ano}`;
  if (dias < 0) return `<p class="validade vencida">Venceu em ${data}. Troque o arquivo para o Go Live voltar.</p>`;
  if (dias > 14) return `<p class="validade">Vale até ${data}</p>`;
  const quando = dias === 0 ? 'hoje' : dias === 1 ? 'amanhã' : `em ${dias} dias`;
  return `<p class="validade perto">Vence ${quando}. Gere outro arquivo antes disso.</p>`;
}

function cartaoServidor(st) {
  const par = (rotulo, valor) => `<div class="par"><span>${rotulo}</span><b>${valor}</b></div>`;
  return `<section class="cartao servidor">
      <div class="cabeca">
        <h2>Servidor da VPN</h2>
        <button data-acao="abrir-troca" ${s.ocupado ? 'disabled' : ''}>${icone('trocar')} Trocar</button>
      </div>
      <div class="nome-servidor"><b>${esc(st.server || '-')}</b><small>${esc(st.endpoint || '')}</small></div>
      ${validade(st.expires)}
      <div class="dados">
        ${par('Última resposta', st.handshake_s < 0 ? 'nenhuma ainda' : `há ${st.handshake_s} s`)}
        ${par('Recebido', bytes(st.rx))}
        ${par('Enviado', bytes(st.tx))}
        ${modoEmUso(st) === 'transmissao' ? par('Transmissões agora', st.streams || 0) : ''}
        ${par('Rotas no túnel', st.routes)}
      </div>
    </section>`;
}

function painel() {
  const st = s.app.status;
  return `${avisos()}
    <div class="painel" data-chave="painel">
      ${cartaoEstado(st)}
      ${cartaoConfig(st)}
      ${cartaoServidor(st)}
    </div>`;
}

// A troca de servidor abre por cima do painel, com as mesmas abas da primeira tela, em vez
// de esticar o cartão do servidor e empurrar o resto da janela.
function modalTroca() {
  if (!s.troca) return '';
  const pronto = prontoParaUsar();
  const noProton = s.proton.aba === 'proton';
  let texto = 'Escolha um arquivo';
  if (s.ocupado === 'trocar') texto = 'Trocando…';
  else if (noProton) texto = 'Trocar para este país';
  else if (pronto) texto = `Trocar para ${esc(s.escolhido.server || s.escolhido.name)}`;
  // Antes de escolher o país, o botão que segue é o do próprio login.
  const confirmar = noProton && !pronto ? ''
    : `<button class="principal" data-acao="trocar" ${pronto && !s.ocupado ? '' : 'disabled'}>${texto}</button>`;
  return `<div class="fundo-modal" data-acao="fechar-troca" data-chave="modal-troca">
      <section class="modal largo" role="dialog" aria-modal="true" aria-labelledby="titulo-troca">
        <h2 id="titulo-troca">Trocar de servidor</h2>
        ${s.erro ? faixaErro(s.erro, 'erro-troca') : ''}
        ${escolhaArquivo('Arraste outro arquivo <b>.conf</b> para cá')}
        <div class="linha-acoes rodape-modal">
          <button class="link" data-acao="fechar-troca" ${s.ocupado ? 'disabled' : ''}>Cancelar</button>
          ${confirmar}
        </div>
      </section>
    </div>`;
}

function desenharRodape() {
  if (!s.app) return '';
  let direita = '';
  if (s.app.installed) {
    direita = s.confirmandoRemocao
      ? `<span class="confirmar">Remover o serviço e o túnel deste computador?
          <button class="perigo" data-acao="remover">Remover</button>
          <button class="link" data-acao="cancelar-remocao">Cancelar</button></span>`
      : `<button class="link" data-acao="pedir-remocao">Desinstalar</button>`;
  }
  return `<span class="lado"><button class="link" data-acao="ajuda">${icone('externo')} Ajuda e perguntas frequentes</button></span>
    <span class="lado">${direita}</span>`;
}

// A pergunta do X. Deixar na bandeja vem primeiro porque é o que mantém o Go Live
// funcionando, e é o que a maioria das pessoas quer ao fechar a janela.
function modalFechar() {
  if (s.desligando) {
    return `<div class="fundo-modal" data-chave="modal-desligando">
      <section class="modal" role="alertdialog" aria-modal="true" aria-label="Desligando o túnel" tabindex="-1">
        <div class="esperando">${icone('gira')}<span>Desligando o túnel. A janela fecha em seguida.</span></div>
      </section>
    </div>`;
  }
  const pedido = s.pedidoFechar;
  if (!pedido) return '';
  return `<div class="fundo-modal" data-acao="fechar-cancelar" data-chave="modal-fechar">
      <section class="modal" role="dialog" aria-modal="true" aria-labelledby="titulo-fechar">
        <h2 id="titulo-fechar">Fechar o DiscordGoLiveBypass?</h2>
        <p>${pedido.bandeja
          ? 'Na bandeja, perto do relógio, o Go Live continua funcionando. Desligando, o Discord volta para a sua conexão, sem Go Live.'
          : 'Com o túnel desligado, o Discord volta para a sua conexão, sem Go Live.'}</p>
        ${s.erro ? faixaErro(s.erro, 'erro-fechar') : ''}
        <div class="acoes">
          ${pedido.bandeja ? `<button class="principal grande" data-acao="fechar-bandeja">Deixar na bandeja</button>` : ''}
          <button class="grande perigo-cheio" data-acao="fechar-parar">Desligar o túnel e fechar</button>
        </div>
        <div class="rodape-modal">
          ${marcar('data-lembrar', s.lembrarFechar, 'Não perguntar de novo')}
          <button class="link" data-acao="fechar-cancelar">Cancelar</button>
        </div>
      </section>
    </div>`;
}

// A tela é montada de novo a cada consulta ao serviço, de 3 em 3 segundos, mas só o que
// mudou de fato vai para a página. Trocar tudo de uma vez recriava o campo em que a pessoa
// estava digitando, e o cursor voltava para o começo; também fechava listas abertas e
// piscava o botão sob o mouse.
function desenhar() {
  if (!s.app) return;
  document.getElementById('versao').textContent = s.app.version;
  aplicar(tela, configurado() ? painel() : telaInicial());
  aplicar(rodape, desenharRodape());
  // Uma por vez: fechar no meio da troca de servidor mostra a pergunta, e a troca volta depois.
  aplicar(sobreposicao, modalFechar() || modalTroca());
  cuidarDoFoco();
}

// Com uma janela por cima, o Tab não pode passear pelo que está atrás dela. Ao fechar, o foco
// volta para o botão que a abriu.
let focoAntes = null;
let sobrepostaAntes = '';

function cuidarDoFoco() {
  const janela = sobreposicao.querySelector('.modal');
  const atual = janela ? janela.parentElement.dataset.chave : '';
  if (atual === sobrepostaAntes) return;
  if (!sobrepostaAntes) focoAntes = document.activeElement;
  sobrepostaAntes = atual;
  for (const parte of [document.querySelector('.barra'), tela, rodape]) parte.inert = Boolean(janela);
  if (janela) {
    (janela.querySelector('button:not(:disabled), input, select') || janela).focus({ focusVisible: false });
  } else if (focoAntes?.isConnected) {
    focoAntes.focus({ focusVisible: false });
  }
}

function aplicar(alvo, html) {
  const modelo = document.createElement('template');
  modelo.innerHTML = html;
  juntarFilhos(alvo, modelo.content);
}

// Dois elementos são o mesmo quando têm a mesma tag, a mesma chave e a mesma primeira
// classe. A chave separa o que pode aparecer e sumir no meio da lista, como os avisos, e
// também os campos: o e-mail nunca é reaproveitado como campo do código.
function chave(no) {
  if (no.nodeType !== Node.ELEMENT_NODE) return '';
  const d = no.dataset || {};
  return no.id || d.chave || d.campo || d.pref || d.arquivo || '';
}

function mesmo(a, b) {
  if (a.nodeType !== b.nodeType || a.nodeName !== b.nodeName) return false;
  if (a.nodeType !== Node.ELEMENT_NODE) return true;
  return chave(a) === chave(b) && (a.classList[0] || '') === (b.classList[0] || '')
    && (a.nodeName !== 'INPUT' || a.type === b.type);
}

function juntarFilhos(atual, novo) {
  let cursor = atual.firstChild;
  for (const filho of [...novo.childNodes]) {
    let par = cursor;
    if (chave(filho)) {
      while (par && !mesmo(par, filho)) par = par.nextSibling;
    } else if (par && !mesmo(par, filho)) {
      par = null;
    }
    if (!par) {
      atual.insertBefore(filho, cursor);
      continue;
    }
    if (par !== cursor) atual.insertBefore(par, cursor);
    juntar(par, filho);
    cursor = par.nextSibling;
  }
  while (cursor) {
    const proximo = cursor.nextSibling;
    cursor.remove();
    cursor = proximo;
  }
}

function juntar(atual, novo) {
  if (atual.nodeType !== Node.ELEMENT_NODE) {
    if (atual.nodeValue !== novo.nodeValue) atual.nodeValue = novo.nodeValue;
    return;
  }
  for (const { name, value } of [...novo.attributes]) {
    if (atual.getAttribute(name) !== value) atual.setAttribute(name, value);
  }
  for (const { name } of [...atual.attributes]) {
    if (!novo.hasAttribute(name)) atual.removeAttribute(name);
  }
  // Lido antes de juntar os filhos, que levam as opções novas de um select para a página.
  const valor = novo.value;
  const marcado = novo.checked;
  juntarFilhos(atual, novo);

  // Depois que a pessoa mexe num campo, o atributo value não muda mais o que aparece nele.
  // O estado manda nos campos parados; o que está com o foco fica como a pessoa deixou.
  if (atual === document.activeElement) return;
  if (atual.nodeName === 'INPUT' && atual.type === 'checkbox') atual.checked = marcado;
  else if (atual.nodeName === 'INPUT' && atual.value !== valor) atual.value = valor;
  else if (atual.nodeName === 'SELECT' && atual.value !== valor) atual.value = valor;
}

// Como acao(), mas o erro aparece dentro do formulário do Proton, onde a pessoa está olhando.
async function acaoProton(fn) {
  if (s.ocupado) return;
  s.ocupado = 'proton';
  s.proton.erro = '';
  desenhar();
  try {
    await fn();
  } catch (e) {
    s.proton.erro = motivo(e);
    if (s.proton.etapa === 'verificacao') s.proton.etapa = 'login';
  }
  s.ocupado = '';
  desenhar();
}

// O arquivo que o botão de trocar ou de ativar vai usar. No login do Proton ele ainda não
// existe e é gerado aqui: com um botão só para isso, quem o clicava achava que tinha terminado,
// e o túnel seguia no servidor de antes. Sem resposta, o motivo já está no formulário.
async function arquivoParaUsar() {
  if (s.proton.aba !== 'proton') return s.escolhido;
  let info;
  try {
    info = await go().ProtonGerar(s.proton.pais);
  } catch (e) {
    // O Go encerra a sessão mesmo quando não consegue gerar, então só resta entrar de novo.
    s.proton = { ...novoProton('proton'), email: s.proton.email, erro: motivo(e) };
    return null;
  }
  // Se a troca falhar daqui para a frente, o arquivo fica marcado na lista para tentar de novo.
  s.candidatos = [info, ...s.candidatos.filter((c) => c.origin !== 'proton')];
  s.escolhido = info;
  s.proton = novoProton();
  return info;
}

// Ações -------------------------------------------------------------------------------

const acoes = {
  escolher: async () => escolher(await go().EscolherArquivo()),
  proton: () => go().AbrirProton(),
  ajuda: () => go().AbrirAjuda(),
  baixar: () => go().AbrirRelease(),
  ativar: () => acao('ativar', async () => {
    const discordAberto = (s.app?.discord_open?.length || 0) > 0;
    const arquivo = await arquivoParaUsar();
    if (!arquivo) return;
    await go().Ativar(arquivo.path, s.iniciarComWindows);
    s.escolhido = null;
    await depoisDeLigar(discordAberto);
  }),
  ligar: () => acao('ligar', async () => {
    const discordAberto = (s.app?.discord_open?.length || 0) > 0;
    await go().Ligar();
    await depoisDeLigar(discordAberto);
  }),
  desligar: () => acao('desligar', () => go().Desligar()),
  'abrir-discord': () => acao('abrir-discord', () => go().AbrirDiscord()),
  trocar: () => acao('trocar', async () => {
    const arquivo = await arquivoParaUsar();
    if (!arquivo) return;
    await go().TrocarArquivo(arquivo.path);
    s.troca = false;
    s.escolhido = null;
    s.proton = novoProton();
    s.saida = null;
    s.conferidoEm = 0;
  }),
  'abrir-troca': () => {
    s.troca = true;
    s.escolhido = null;
    s.erro = '';
    s.proton = novoProton();
    desenhar();
    carregarCandidatos();
  },
  // Fechar no meio do login encerra a sessão que o Proton já tinha aberto.
  'fechar-troca': () => {
    if (s.ocupado) return;
    if (s.proton.etapa === 'paises') go().ProtonCancelar();
    s.troca = false;
    s.escolhido = null;
    s.erro = '';
    s.proton = novoProton();
    desenhar();
  },
  reiniciar: () => acao('reiniciar', async () => {
    await go().ReiniciarDiscord();
    s.modoTrocadoEm = 0;
  }),
  atualizar: () => acao('atualizar', () => go().Atualizar()),
  consertar: () => acao('consertar', () => go().Atualizar()),
  'pedir-remocao': () => { s.confirmandoRemocao = true; desenhar(); },
  'cancelar-remocao': () => { s.confirmandoRemocao = false; desenhar(); },
  remover: () => acao('remover', () => go().Desinstalar()),
  'fechar-bandeja': async () => {
    const lembrar = s.lembrarFechar;
    s.pedidoFechar = null;
    s.lembrarFechar = false;
    desenhar();
    await go().FecharParaBandeja(lembrar);
    if (lembrar) s.prefs = await go().Preferencias();
  },
  // Fora do acao(): fechar não espera um login do Proton ou uma instalação terminar.
  'fechar-parar': async () => {
    if (s.desligando) return;
    s.desligando = true;
    s.erro = '';
    desenhar();
    try {
      await go().PararEFechar(s.lembrarFechar);
      s.pedidoFechar = null;
    } catch (e) {
      s.erro = motivo(e);
    }
    s.desligando = false;
    desenhar();
  },
  'fechar-cancelar': () => {
    s.pedidoFechar = null;
    s.lembrarFechar = false;
    s.erro = '';
    desenhar();
  },
  'proton-criar': () => go().AbrirCadastroProton(),
  'proton-entrar': () => acaoProton(async () => {
    const p = s.proton;
    const resposta = await go().ProtonEntrar({ email: p.email, senha: p.senha, codigo: p.codigo });
    if (resposta.etapa === 'codigo') {
      p.etapa = 'codigo';
      return;
    }
    // Daqui em diante a senha não serve para mais nada.
    p.senha = '';
    p.codigo = '';
    p.paises = resposta.paises;
    p.pais = '';
    p.etapa = 'paises';
  }),
  'proton-cancelar': () => {
    go().ProtonCancelar();
    s.proton = { ...novoProton('proton'), email: s.proton.email };
    desenhar();
  },
};

document.addEventListener('click', (evento) => {
  const tema = evento.target.closest('[data-tema]');
  if (tema) {
    salvarPreferencias({ tema: tema.dataset.tema });
    return;
  }
  const aba = evento.target.closest('[data-aba]');
  if (aba) {
    if (!s.ocupado) s.proton.aba = aba.dataset.aba;
    desenhar();
    return;
  }
  const modo = evento.target.closest('[data-modo]');
  if (modo) {
    if (modo.disabled || modo.getAttribute('aria-checked') === 'true') return;
    acao('modo', async () => {
      await go().TrocarModo(modo.dataset.modo);
      s.modoTrocadoEm = Date.now();
    });
    return;
  }
  const alvo = evento.target.closest('[data-acao], [data-arquivo]');
  if (!alvo || alvo.disabled) return;
  // O fundo escurecido fecha a pergunta, mas um clique dentro do cartão não pode subir até ele.
  if (alvo.classList.contains('fundo-modal') && evento.target !== alvo) return;
  if (alvo.dataset.arquivo) {
    escolher([...s.candidatos, s.escolhido].find((c) => c && c.path === alvo.dataset.arquivo));
    return;
  }
  const fn = acoes[alvo.dataset.acao];
  if (fn) fn();
});

document.addEventListener('change', (evento) => {
  if (evento.target.matches('[data-lembrar]')) {
    s.lembrarFechar = evento.target.checked;
    return;
  }
  if (evento.target.matches('[data-iniciar]')) {
    s.iniciarComWindows = evento.target.checked;
    return;
  }
  if (evento.target.matches('[data-autostart]')) {
    const ligar = evento.target.checked;
    acao('iniciar', () => go().IniciarComWindows(ligar));
    return;
  }
  const campo = evento.target.closest('[data-pref]');
  if (!campo) return;
  salvarPreferencias({ [campo.dataset.pref]: campo.type === 'checkbox' ? campo.checked : campo.value });
});

document.addEventListener('keydown', (evento) => {
  if (evento.key === 'Escape') {
    if (s.pedidoFechar) acoes['fechar-cancelar']();
    else if (s.troca) acoes['fechar-troca']();
  }
  if (evento.key === 'Enter' && evento.target.matches('input[data-campo]')) {
    evento.preventDefault();
    acoes['proton-entrar']();
  }
});

document.addEventListener('input', (evento) => {
  const campo = evento.target.closest('[data-campo]');
  if (campo) s.proton[campo.dataset.campo] = campo.value;
});

window.runtime.EventsOn('arquivo-solto', (info) => escolher(info));
window.runtime.EventsOn('atualizar', () => atualizar());
window.runtime.EventsOn('proton-verificacao', () => {
  s.proton.etapa = 'verificacao';
  desenhar();
});
window.runtime.EventsOn('pedido-fechar', (temBandeja) => {
  s.pedidoFechar = { bandeja: Boolean(temBandeja) };
  s.erro = '';
  desenhar();
});
window.runtime.EventsOn('desligando', () => {
  s.desligando = true;
  s.pedidoFechar = null;
  desenhar();
});
window.runtime.EventsOn('falha-ao-desligar', (motivo) => {
  s.desligando = false;
  s.erro = `Não consegui desligar o túnel, e por isso a janela continua aberta: ${motivo}`;
  desenhar();
});
document.addEventListener('visibilitychange', () => { if (!document.hidden) atualizar(); });

aplicarTema();
go().Preferencias().then((prefs) => { s.prefs = prefs; aplicarTema(); desenhar(); }).catch(() => {});
atualizar().then(carregarCandidatos);
go().VersaoNova().then((tag) => { s.versaoNova = tag; desenhar(); }).catch(() => {});
setInterval(atualizar, 3000);
