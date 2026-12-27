<div align="center">

<img src="winres/icone-256.png" alt="" width="96">

# DiscordGoLiveBypass

**Devolve o Go Live do Discord para quem está no Brasil. Só a transmissão passa por uma VPN: a voz da chamada, o jogo e o resto do computador continuam na sua conexão.**

[![Versão](https://img.shields.io/github/v/release/thomassolcia/DiscordGoLiveBypass?style=flat-square&label=vers%C3%A3o&color=5865F2)](../../releases/latest)
[![Downloads](https://img.shields.io/github/downloads/thomassolcia/DiscordGoLiveBypass/total?style=flat-square&label=downloads&color=5865F2)](../../releases)
![Windows](https://img.shields.io/badge/plataforma-Windows%2010%20e%2011-0078D4?style=flat-square)

[**Baixar**](../../releases/latest) · [Como usar](#como-usar) · [É seguro?](#é-seguro) · [FAQ](#faq)

<img src="docs/janela-escura.png" alt="Janela do programa com o Go Live liberado, mostrando o que sai pela VPN e o que continua na conexão da pessoa" width="720">

</div>

## Como usar

1. **Crie uma conta grátis no [Proton VPN](https://protonvpn.com).** Não precisa instalar o aplicativo deles.
2. **Baixe e abra o programa.** Na [última versão](../../releases/latest), pegue o `.zip`, extraia numa pasta e abra o `DiscordGoLiveBypass.exe`. Se o Windows avisar que não reconhece o programa, clique em **Mais informações** e em **Executar assim mesmo**. O motivo do aviso está em [É seguro?](#é-seguro)
3. **Entre com a conta.** Na aba **Entrar com o Proton**, digite o e-mail e a senha e escolha um país.
4. **Clique em Ativar o Go Live** e responda **Sim** ao Windows. O Discord abre sozinho e é só transmitir. Se ele já estava aberto, a janela pede para reiniciá-lo.

<p align="center">
  <img src="docs/primeira-tela.png" alt="Primeira tela do programa, com a aba Entrar com o Proton aberta e o botão Ativar o Go Live" width="720">
</p>

Dali em diante não há o que fazer: o túnel liga junto com o computador e o programa fica só com o ícone perto do relógio, às vezes atrás da setinha. O `.zip` pode ir para a lixeira.

## Bom saber antes

- **Quem assiste também precisa estar com o Go Live liberado**, por este programa ou por uma VPN. Sem isso, a imagem pode não abrir para a pessoa.
- **A câmera e o Discord no navegador** só funcionam com **O Discord inteiro** marcado nas configurações. Nesse modo a voz também passa pela VPN e fica mais lenta. Depois de trocar, saia da chamada e entre de novo.
- **O texto das mensagens vai junto pela VPN**, porque usa a mesma conexão que libera o Go Live. Dá perto de um décimo de segundo a mais.
- **Só funciona no Windows 10 e 11.** Não existe versão para celular, Mac ou Linux.

## É seguro?

**O aviso do Windows e do antivírus** aparece porque o programa não tem assinatura digital, instala um serviço e cria um adaptador de rede. O código está todo aqui, e quem monta o executável é o GitHub, a partir dele e com registro público. Dá para [conferir se o seu arquivo é o mesmo](docs/como-funciona.md#conferir-o-arquivo-que-você-baixou).

**A senha do Proton** não é gravada nem enviada: como no aplicativo oficial, o login só prova que você sabe a senha. A chave da VPN fica no seu computador, numa pasta que só o sistema e os administradores leem.

**O Discord** não é modificado. Para saber quando uma transmissão abre, o programa lê o registro que o próprio Discord grava no seu computador, e nada dele é guardado nem enviado.

**O que passa pela VPN** passa pelo servidor que você escolheu, então a confiança que vale é a que você tem nela. Quanto a banimento, é o mesmo que usar uma VPN, coisa que muita gente faz sem problema. Mas não existe garantia, e a decisão é sua.

## FAQ

**Apareceu uma mensagem de erro?** Procure o texto dela em [Problemas e mensagens](docs/problemas.md).

<details>
<summary><strong>O Go Live continua bloqueado ou dá Erro 2012</strong></summary>
<br>

1. Veja se a janela diz **Go Live liberado**. Se ela pedir para reiniciar o Discord, reinicie por ali.
2. Confirme que quem assiste também está com o Go Live liberado.
3. Desative qualquer plugin de bypass do Vencord ou do BetterDiscord.
4. Nas configurações, troque para **O Discord inteiro**, saia da chamada e entre de novo.

Se não resolver, [veja o que mais conferir](docs/problemas.md#o-go-live-continua-bloqueado-ou-dá-erro-2012).
</details>

<details>
<summary><strong>Vai ficar lento?</strong></summary>
<br>

A voz, as imagens, o jogo e o resto do computador não mudam. A transmissão dá a volta pelo servidor da VPN e chega com um pouco mais de atraso. Se ela engasgar, troque de servidor: os gratuitos do Proton às vezes ficam cheios.

No modo **O Discord inteiro**, a voz faz a mesma volta, e com o Proton gratuito nos Estados Unidos isso passa de 200 ms.
</details>

<details>
<summary><strong>Funciona no PTB, no Canary e no Phoenix?</strong></summary>
<br>

Funciona, e no Discord normal também. Você não precisa dizer qual usa.
</details>

<details>
<summary><strong>Por que não usar uma VPN comum?</strong></summary>
<br>

Dá, e funciona. Só que ela leva o computador inteiro: o jogo ganha ping, a voz da chamada também, e banco, streaming e downloads passam a sair por ela. Aqui só o Go Live vai pela VPN.
</details>

<details>
<summary><strong>Quero usar outra VPN, ou não quero digitar a senha do Proton</strong></summary>
<br>

Use um arquivo WireGuard, na aba **Tenho o arquivo .conf**. Serve o de qualquer VPN que ofereça um.

No Proton, entre em [account.protonvpn.com](https://account.protonvpn.com/downloads), abra **Downloads**, vá até **WireGuard configuration**, escolha **Windows** e um servidor gratuito fora do Brasil e clique em **Create**. O arquivo baixado aparece sozinho na janela.
</details>

<details>
<summary><strong>Quero trocar de servidor</strong></summary>
<br>

Clique em **Trocar**, no cartão **Servidor da VPN**, e escolha outro país ou outro arquivo.

O acesso gerado pela conta do Proton vale cerca de um ano. A data fica nesse mesmo cartão e vira um aviso duas semanas antes. Quando ela chegar, é só gerar outro do mesmo jeito.
</details>

<details>
<summary><strong>Não quero que ele inicie com o Windows</strong></summary>
<br>

Abra a janela pelo ícone perto do relógio e desligue **Iniciar com o Windows**, em **Configurações**. O túnel passa a ligar só quando você abrir o programa.
</details>

<details>
<summary><strong>Eu já usava uma versão anterior</strong></summary>
<br>

Abra o `.exe` novo, clique em **Atualizar**, responda **Sim** ao Windows e reinicie o Discord. O arquivo da VPN e as suas escolhas continuam.

Quem vem da 2.1 ou de antes e usa câmera precisa trocar para **O Discord inteiro** nas configurações, porque o padrão mudou.
</details>

<details>
<summary><strong>Como eu desinstalo?</strong></summary>
<br>

Clique em **Desinstalar**, no canto de baixo da janela. Sai tudo, inclusive a chave da VPN, e o Discord volta a usar só a sua conexão. Sobra o cache da janela, em `%APPDATA%\DiscordGoLiveBypass.exe`, que não tem nada seu e dá para apagar.
</details>

## Por que o Go Live foi bloqueado

Em 17 de agosto de 2026, a ANPD [determinou](https://www.gov.br/anpd/pt-br/assuntos/noticias/em-medida-preventiva-anpd-determina-que-discord-suspenda-transmissoes-ao-vivo-no-brasil) que o Discord suspendesse a transmissão de tela e vídeo no Brasil, depois de um caso grave que envolveu a morte de uma adolescente. O Discord cumpriu e publicou uma [carta à comunidade brasileira](https://discord.com/blog/a-letter-to-the-discord-community-in-brazil).

O bloqueio é por região, e por isso sair por um endereço de fora o desfaz. Este projeto não opina sobre a decisão nem sobre o caso: ele muda a rota da sua conexão, como uma VPN faria.

## Mais sobre o projeto

- [Problemas e mensagens](docs/problemas.md): o que fazer com cada erro e como pedir ajuda numa issue.
- [Como funciona por dentro](docs/como-funciona.md): o que entra no túnel, o login do Proton, a segurança e o que fica instalado.
- [Contribuindo](CONTRIBUTING.md): compilar do código-fonte, testes e organização do código.

## Créditos

A ideia de usar um túnel WireGuard veio do [GoLiveBypass](https://github.com/bezumiya/GoLiveBypass), e o caminho do login no Proton segue o [protonvpn-wg-confgen](https://github.com/hatemosphere/protonvpn-wg-confgen). Os dois são GPL-3.0, e [este projeto também](LICENSE).

O túnel usa o driver WireGuardNT e as bibliotecas da WireGuard LLC, a janela usa o [Wails](https://wails.io) e o login usa o `go-srp` do Proton, cada um sob a sua licença. WireGuard é marca registrada de Jason A. Donenfeld, e este projeto não tem relação com ele.
