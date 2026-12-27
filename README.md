<div align="center">

<img src="winres/icone-256.png" alt="" width="96">

# DiscordGoLiveBypass

**Passa o Go Live do Discord por uma VPN fora do Brasil e deixa a voz, as imagens e o resto do computador na sua conexão.**

[![Versão](https://img.shields.io/github/v/release/thomassolcia/DiscordGoLiveBypass?style=flat-square&label=vers%C3%A3o&color=5865F2)](../../releases/latest)
[![Downloads](https://img.shields.io/github/downloads/thomassolcia/DiscordGoLiveBypass/total?style=flat-square&label=downloads&color=5865F2)](../../releases)
[![Build](https://img.shields.io/github/actions/workflow/status/thomassolcia/DiscordGoLiveBypass/ci.yml?style=flat-square&label=build)](../../actions)
[![Licença](https://img.shields.io/github/license/thomassolcia/DiscordGoLiveBypass?style=flat-square&label=licen%C3%A7a)](LICENSE)
![Windows](https://img.shields.io/badge/plataforma-Windows%2010%20e%2011-0078D4?style=flat-square)

[**Baixar**](../../releases/latest) · [Como usar](#como-usar) · [FAQ](#faq) · [Compilar](#compilar-do-código-fonte)

</div>

Você abre o programa, entra com a sua conta gratuita do Proton VPN ou escolhe um arquivo WireGuard, e clica em Ativar. A partir daí um serviço do Windows mantém um túnel que leva para fora do Brasil só o que o Discord precisa para liberar o Go Live, desde que o computador liga. Você abre o Discord pelo atalho de sempre e o Go Live funciona.

<p align="center">
  <img src="docs/janela-escura.png" alt="Janela do DiscordGoLiveBypass no tema escuro, com o Go Live liberado, o caminho de cada parte da conexão e as configurações" width="49%">
  <img src="docs/janela-clara.png" alt="A mesma janela no tema claro" width="49%">
</p>

> **Windows 10 e 11.** Por padrão, só o gateway e a API do Discord, por onde passa também o texto das mensagens, e as transmissões mudam de rota. A voz da chamada, as imagens, os anexos, o jogo que você está transmitindo e o resto do computador continuam na sua conexão normal. Quem precisa da câmera pode pôr o Discord inteiro no túnel, com a voz mais lenta. O servidor de saída é o da sua VPN, então a confiança que vale é a que você tem nela.

## Por que o Go Live parou de funcionar

Em 17 de agosto de 2026, a ANPD determinou, em [medida preventiva](https://www.gov.br/anpd/pt-br/assuntos/noticias/em-medida-preventiva-anpd-determina-que-discord-suspenda-transmissoes-ao-vivo-no-brasil), que o Discord suspendesse transmissão de tela e vídeo no Brasil. A decisão veio depois de um caso grave, envolvendo a morte de uma adolescente alvo de uma campanha coordenada de assédio em várias plataformas. O Discord cumpriu a ordem e publicou uma [carta à comunidade brasileira](https://discord.com/blog/a-letter-to-the-discord-community-in-brazil) dizendo que trabalha para restaurar os recursos.

Na prática, para quem está no Brasil:

| parou | continua |
| --- | --- |
| Go Live, transmissão de tela, chamadas de vídeo | mensagens, servidores, canais de voz sem vídeo |

O bloqueio é aplicado por região, e é por isso que sair por um IP de fora o desfaz. Este projeto não opina sobre a decisão da ANPD nem sobre o caso que a motivou: ele muda a rota da sua conexão, como uma VPN faria.

## Por que um túnel, e não mais um proxy

Até a 1.0.4 o programa abria o Discord com `--proxy-server`, apontando para um proxy SOCKS5 gratuito. Isso liberava os botões, mas desviava só o que o Chromium do Discord faz: o gateway, a API e o resto do HTTP. Voz e vídeo saem por outro caminho, o motor de mídia nativo, em UDP, que ignora esse parâmetro, e por isso continuavam saindo do IP brasileiro.

No começo de setembro o Discord passou a recusar essa combinação. A transmissão liberava, mas quem tentava assistir ficava no carregamento e caía em "Stream failed to start", **Erro 2012**, que é o tempo limite de 20 segundos esperando o primeiro quadro de vídeo. Proxy gratuito e Tor não carregam UDP, então nenhum ajuste no modelo antigo resolvia.

Desde a 2.0, o programa liga um túnel WireGuard e põe nele as faixas de IP do Discord: gateway, API, CDN e os servidores de voz e vídeo. Tudo o que o Discord faz sai pelo mesmo IP de fora, UDP incluso. A 2.1 manteve o túnel e trocou a janela preta por um aplicativo de verdade.

Levar o Discord inteiro tinha um preço. A voz ia até o servidor da VPN e voltava, e com o Proton gratuito, que sai nos Estados Unidos, a chamada passava de 200 ms. Pior: o Discord escolhe a região da chamada pelo IP de quem pergunta, então quem estava no Brasil caía num servidor de Seattle. Nos testes da 2.2, a transmissão abriu para quem assistia com só o gateway, a API e a conexão da própria transmissão saindo pela VPN. Por isso, agora é só isso que passa pelo túnel, e o texto das mensagens vai junto, porque usa essas mesmas conexões. A voz, as imagens, os anexos e o teste de latência voltam para a sua conexão, e a chamada volta para um servidor do Brasil. A câmera é a exceção, e está explicada em [Só o Go Live ou o Discord inteiro](#só-o-go-live-ou-o-discord-inteiro).

## Como usar

### A VPN

O túnel precisa de um servidor WireGuard. O jeito gratuito é uma conta no Proton VPN, criada em [protonvpn.com](https://protonvpn.com). Não precisa instalar o aplicativo do Proton. Com a conta em mãos, há dois caminhos:

- **Entrar com a conta dentro do programa.** Na aba **Entrar com o Proton**, você digita o e-mail e a senha e escolhe o país. A configuração é gerada no mesmo clique que ativa o túnel ou troca de servidor. Se a conta tiver verificação em duas etapas, ele pede o código; se o Proton pedir para confirmar que é você, a página dele abre numa janelinha.
- **Baixar o arquivo no site.** Em [account.protonvpn.com](https://account.protonvpn.com/downloads), abra **Downloads**, vá até **WireGuard configuration**, escolha **Windows** e um servidor gratuito fora do Brasil, clique em **Create** e baixe o `.conf`.

Qualquer outra VPN que entregue um arquivo WireGuard serve do mesmo jeito, e quem já paga uma usa o arquivo dela.

### Da primeira vez

1. Baixe o `.zip` na aba [Releases](../../releases) e extraia numa pasta.
2. Abra o `DiscordGoLiveBypass.exe`.
3. Entre com a conta do Proton, ou deixe a janela achar o `.conf` que você baixou: ele aparece sozinho na lista, vindo da pasta Downloads. Se estiver em outro lugar, arraste para a janela ou clique em **Escolher**.
4. Confira as duas opções acima do botão: abrir o Discord quando o túnel ligar e **Iniciar com o Windows, com o ícone perto do relógio**. As duas vêm marcadas.
5. Clique em **Ativar** e responda **Sim** no aviso do Windows. É a única vez que ele pede permissão de administrador: para instalar o serviço que mantém o túnel.

Com a primeira opção marcada, o Discord abre sozinho quando o túnel liga. Se ele já estava aberto e continuou nas conexões de antes, a janela pede para reiniciar, e o botão faz isso por você.

A instalação copia o programa para Arquivos de Programas e põe um atalho no menu Iniciar. O `.zip` baixado pode ir para a lixeira.

### No dia a dia

Com **Iniciar com o Windows** ligado, nada. O túnel liga junto com o computador, e quando você entra na sua conta o programa abre na bandeja, perto do relógio, só com o ícone. Ele nunca fica rodando escondido: se o túnel está ligado, o ícone está lá. O Windows 11 costuma guardar ícone novo atrás da setinha da bandeja; para deixá-lo sempre à vista, arraste-o para fora dela. Você abre o Discord pelo atalho de sempre.

Com a opção desligada, nada do programa roda quando o computador liga. O túnel sobe quando você abre o DiscordGoLiveBypass, e a janela pode ir para a bandeja enquanto você usa o Discord.

A janela serve para ver e mexer. No alto ela diz se o Go Live está liberado e desenha o caminho de cada coisa: o que sai pela VPN, com o país em que o Discord vê você, e o que continua na sua conexão. Dali você liga e desliga o túnel, troca o servidor e abre o Discord. Minimizar esconde a janela na bandeja, e o menu do ícone faz as mesmas coisas. O tema claro, escuro ou o do Windows se escolhe no canto de cima.

O X pergunta o que você quer: deixar o programa na bandeja, com o túnel ligado e o Go Live funcionando, ou desligar o túnel e fechar. Marcando **Não perguntar de novo**, a escolha vira o padrão, e dá para trocá-la nas configurações. Com o túnel já desligado não há o que perguntar, e a janela só fecha.

### Configurações

O cartão **Configurações** do painel junta as quatro escolhas, e cada uma muda ali mesmo: o que passa pela VPN, se o programa inicia com o Windows, se o Discord abre quando o túnel liga e o que o X faz.

### Só o Go Live ou o Discord inteiro

Nas configurações, **Pela VPN** escolhe o que passa pelo túnel.

**Só o Go Live** é o padrão. Pelo túnel vão o gateway e a API do Discord, que é onde ele decide o que a conta pode fazer, e cada transmissão, só enquanto ela está aberta, seja a sua ou uma que você está assistindo. O texto das mensagens usa as conexões do gateway e da API e não dá para separar, então ele também vai. A voz, os anexos e as imagens seguem pela sua conexão, sem atraso, e a chamada fica num servidor do Brasil quando é você quem entra primeiro. A câmera não abre para quem assiste, porque ela viaja na mesma conexão da voz e o Discord decide o bloqueio na hora em que essa conexão nasce.

**O Discord inteiro** funciona como até a 2.1: tudo do Discord passa pelo túnel. A câmera volta a funcionar, mas a voz faz a volta até o servidor da VPN e ganha esse atraso.

A troca vale na hora para o túnel, mas uma chamada em andamento continua do jeito que entrou. Depois de trocar, saia e entre de novo na chamada.

## Antes de confiar no arquivo

O Windows vai avisar que o programa não tem assinatura digital, e desconfiar de `.exe` baixado da internet é o instinto certo.

O binário não é montado na máquina de ninguém: o GitHub Actions compila a partir deste código, com log público na aba **Actions**, e cada release traz um `SHA256SUMS.txt` gerado no mesmo build. Para conferir o que você baixou:

```
Get-FileHash DiscordGoLiveBypass.exe -Algorithm SHA256
```

Se não bater com a linha correspondente do `SHA256SUMS.txt`, apague o arquivo. E quem preferir não confiar em binário nenhum pode [compilar](#compilar-do-código-fonte), com um comando só.

Dentro do executável vai o driver WireGuardNT, o mesmo que o cliente oficial do WireGuard para Windows usa, sem nenhuma modificação. Ele é baixado no build do site oficial e só entra se o hash bater com o que o próprio cliente oficial fixa, e vem assinado pela WireGuard LLC.

Ao abrir, a janela consulta a API pública do GitHub só para saber se existe uma versão mais nova, e mostra um aviso quando existe. Ela nunca baixa nem troca nada sozinha. Nada é enviado nessa consulta, nem identificador nem informação da máquina.

## FAQ

### No dia a dia

<details>
<summary><strong>Preciso de conta numa VPN?</strong></summary>
<br>

Precisa de um servidor WireGuard, e a conta gratuita do Proton VPN é o jeito mais simples de ter um. A conta é sua e o arquivo também: o programa não traz chave embutida, porque uma chave dividida entre milhares de pessoas derruba a conexão de todas (o WireGuard trata cada chave como um aparelho só) e ainda poria o tráfego de todo mundo na conta de uma pessoa.
</details>

<details>
<summary><strong>Por que não usar uma VPN comum direto?</strong></summary>
<br>

Dá, e funciona. A diferença é que a VPN comum leva o computador inteiro: o jogo que você está transmitindo ganha ping, a voz da chamada também, e banco, streaming e downloads passam a sair pelo servidor dela. Aqui só o Go Live vai pelo túnel. Se você não se importa de pôr tudo na VPN, ela resolve com o mesmo esforço.
</details>

<details>
<summary><strong>Preciso abrir o programa toda vez?</strong></summary>
<br>

Não, se **Iniciar com o Windows** estiver ligado, que é o padrão. O túnel fica num serviço do Windows que liga com o computador, e o programa abre sozinho na bandeja quando você entra na conta. Com a opção desligada, o túnel só sobe quando você abre o programa.
</details>

<details>
<summary><strong>Não quero que ele inicie com o Windows</strong></summary>
<br>

Abra o painel pelo ícone da bandeja e desligue **Iniciar com o Windows**, no cartão **Configurações**. O serviço passa a ficar parado quando o computador liga, e o programa some do Iniciar do Windows. Desligar o DiscordGoLiveBypass na aba **Inicializar** do Gerenciador de Tarefas tem o mesmo efeito: da próxima vez que você abrir o programa, ele vê a escolha e acerta o serviço junto.
</details>

<details>
<summary><strong>O que fica instalado no meu computador?</strong></summary>
<br>

Um serviço chamado `DiscordGoLiveBypass`, o programa em `C:\Program Files\DiscordGoLiveBypass`, um atalho no menu Iniciar e o adaptador de rede do túnel, com o driver WireGuardNT. A configuração da VPN, com a chave, fica em `C:\ProgramData\DiscordGoLiveBypass`, numa pasta que só o sistema e os administradores leem. O tema e as outras escolhas da janela ficam em `%APPDATA%\DiscordGoLiveBypass`. Com **Iniciar com o Windows** ligado, há também uma entrada no Iniciar do Windows da sua conta, a mesma que aparece no Gerenciador de Tarefas.

**Desinstalar**, no canto de baixo da janela, remove tudo isso, inclusive o driver, e o arquivo da VPN que a 2.0 guardava na sua conta. Sobra só `%APPDATA%\DiscordGoLiveBypass.exe`, o cache do navegador embutido que desenha a janela, que o Windows mantém em uso até ela fechar. Não tem nada seu ali, e dá para apagar. A cópia do programa que faz a remoção, em `C:\Windows\Temp`, sai sozinha quando o Windows reiniciar.
</details>

<details>
<summary><strong>Vai ficar lento?</strong></summary>
<br>

No modo **Só o Go Live**, a voz, as imagens e o resto do computador não mudam. Quem dá a volta pelo servidor da VPN é a transmissão, então a imagem chega a quem assiste com um pouco mais de atraso, mais ou menos o quanto o servidor está longe.

O texto das mensagens faz a mesma volta. Com o Proton gratuito nos Estados Unidos, uma consulta à API do Discord levou 134 ms pelo túnel e 19 ms direto: perto de um décimo de segundo a mais, que quase não se nota conversando. Se as mensagens demorarem segundos, o mais provável é um servidor da VPN cheio ou longe demais: troque por outro.

No modo **O Discord inteiro**, a voz faz a mesma volta, e com o Proton gratuito nos Estados Unidos isso passa de 200 ms.

O plano gratuito do Proton tem velocidade média e servidores às vezes cheios. Se a transmissão engasgar, gere um arquivo com outro servidor e arraste para a janela.
</details>

<details>
<summary><strong>Funciona no Discord estável, PTB, Canary e Phoenix?</strong></summary>
<br>

Em todos. O túnel pega o tráfego de qualquer um deles, e o serviço acompanha o registro de cada um para saber quando uma transmissão abre. O Phoenix é o cliente novo do Discord, que se instala na mesma pasta do antigo e usa o mesmo atalho; você não precisa saber qual dos dois está aberto. O botão "Abrir o Discord" abre o que já estiver aberto ou, se nenhum estiver, o primeiro instalado: estável, depois PTB, depois Canary.

No Phoenix, o registro só mostra o servidor de uma transmissão depois que ela já conectou, tarde demais para mudar a rota. Por isso, durante uma chamada nele, os servidores de mídia vão todos para o túnel, menos o da voz. Se o Discord puser a transmissão no mesmo servidor da voz, ela sai pela sua conexão e não abre para quem assiste: nesse caso, use **O Discord inteiro**.

O Discord no navegador não escreve esse registro, então no modo **Só o Go Live** o serviço não vê a transmissão abrir e ela sai pela sua conexão. Para transmitir pelo navegador, troque para **O Discord inteiro**.
</details>

<details>
<summary><strong>É seguro digitar a senha do Proton no programa?</strong></summary>
<br>

A senha não sai do computador nem é gravada. O login usa o SRP do Proton, o mesmo do app oficial: o programa só prova ao Proton que conhece a senha, sem enviá-la. Com a sessão aberta, ele gera um par de chaves, pede ao Proton um certificado para a chave pública, monta a configuração e encerra a sessão na hora. O que fica é só a configuração, igual à que o site entregaria, guardada na pasta protegida do serviço.

Uma ressalva honesta: o Proton não tem uma API pública para programas de terceiros. O programa fala com a mesma API do app oficial para Linux e se apresenta como ele, como fazem outras ferramentas da comunidade. Se um dia o Proton mudar isso, o login para de funcionar até sair uma versão nova, e o caminho do arquivo `.conf` baixado no site continua valendo.
</details>

<details>
<summary><strong>O Proton pediu uma verificação</strong></summary>
<br>

De vez em quando o Proton pede para confirmar que é você, com um CAPTCHA ou com um código enviado por e-mail. A página oficial dele abre numa janelinha separada. Resolvido ali, a janelinha fecha sozinha e o login continua de onde parou.

Se aparecer que essa verificação só dá para fazer no site, entre uma vez em [account.proton.me](https://account.proton.me) por este mesmo computador e tente de novo, ou baixe o `.conf` no site.
</details>

<details>
<summary><strong>Quero trocar de servidor ou de VPN</strong></summary>
<br>

Clique em **Trocar**, no cartão **Servidor da VPN**. Na tela que abre, você escolhe outro arquivo `.conf` ou entra com a conta do Proton, escolhe o país e clica em **Trocar para este país**; arrastar um arquivo para a janela abre a mesma tela. O túnel passa a usar o novo servidor na hora.

A configuração gerada pela conta tem validade: o programa pede um ano ao Proton, e a data que ele concedeu fica à vista no cartão do servidor. Faltando duas semanas, ela vira um aviso. É só gerar outra antes do dia, pelo mesmo caminho.
</details>

<details>
<summary><strong>O serviço lê o registro do Discord?</strong></summary>
<br>

Lê. No modo **Só o Go Live**, é assim que ele sabe a hora de pôr uma transmissão no túnel: o Discord anota no `renderer_js.log`, dentro de `%APPDATA%\discord\logs` (ou `discordptb` e `discordcanary`), quando vai abrir uma transmissão e a que servidor de mídia conectou. O Phoenix anota as chamadas no `libdiscord.log`, em `%LOCALAPPDATA%\Discord\phoenix\logs`. Quando o túnel liga, ele lê o que já está escrito, para saber se há uma chamada aberta, e depois acompanha esses arquivos enquanto eles crescem. Só essas linhas interessam. O Phoenix guarda a pasta dele só para a sua conta, sem deixar nem o sistema entrar, e o serviço abre o arquivo com o direito de backup do Windows, que só serve para ler. Nada deles é guardado nem sai do computador. No registro do próprio serviço fica só a hora em que cada transmissão abre e fecha e o servidor do Discord que ela usou.

No modo **O Discord inteiro**, o registro não é usado para nada.
</details>

<details>
<summary><strong>Eu usava a 2.2, o que muda?</strong></summary>
<br>

Abra o `.exe` novo, clique em **Atualizar** e responda **Sim** no aviso do Windows. O arquivo da VPN e as suas escolhas continuam. Se a janela antiga estiver na bandeja, a nova a fecha sozinha. O túnel liga com o Windows como antes, só que agora com o ícone perto do relógio, e dá para desligar isso no painel. Reinicie o Discord depois de atualizar.
</details>

<details>
<summary><strong>Eu usava a 2.1, o que muda?</strong></summary>
<br>

Depois de atualizar, o túnel começa no modo **Só o Go Live**: a voz volta para a sua conexão e a chamada para um servidor do Brasil. Se você usa câmera, troque para **O Discord inteiro** nas configurações. Feche o Discord pela bandeja, em **Sair**, e abra de novo, para ele refazer o teste de latência pela sua conexão.
</details>

<details>
<summary><strong>Eu usava a 2.0, o que muda?</strong></summary>
<br>

O `.bat`, a janela preta e a permissão de administrador a cada abertura saíram. Abra a 2.1 uma vez: ela acha sozinha o arquivo que a 2.0 tinha guardado, e depois de ativar você não precisa mais dela no dia a dia. O atalho "Discord sem bloqueio" da 2.0 pode ser apagado.
</details>

### Quando dá errado

<details>
<summary><strong>A janela diz que falta reiniciar o Discord</strong></summary>
<br>

O Discord já estava conectado quando o túnel ligou, e uma conexão aberta não muda de caminho no meio. Enquanto ele não reconecta, o Go Live continua bloqueado, mesmo com o túnel funcionando. Clique em **Reiniciar o Discord**: só o Discord que está de fora reinicia, e a chamada em andamento cai. O aviso some sozinho se ele reconectar por conta própria.
</details>

<details>
<summary><strong>A janela diz que ainda não achou o registro do Discord</strong></summary>
<br>

O modo **Só o Go Live** precisa ler o registro do Discord para saber quando uma transmissão abre. Se nenhum Discord instalado nesta conta tem um registro que o serviço saiba ler, ele leva o Discord inteiro pela VPN, para o Go Live não ficar bloqueado. Abra o Discord uma vez, desligue o túnel e ligue de novo.
</details>

<details>
<summary><strong>A janela mostra "Servidor sem resposta"</strong></summary>
<br>

O servidor da VPN parou de responder. Enquanto isso, o serviço tira o Discord do túnel, para ele continuar funcionando, só sem Go Live. Quando o servidor volta, o túnel volta sozinho. Se demorar, clique em **Trocar de servidor** e use outro.

Se a mensagem disser que a configuração do Proton venceu, esperar não adianta: o Proton deixou de aceitar aquele arquivo. Gere outro do mesmo jeito que gerou o primeiro.
</details>

<details>
<summary><strong>As mensagens ou as imagens param de carregar com o túnel ligado</strong></summary>
<br>

Até a 2.2 isso acontecia em algumas conexões por dois motivos: os pacotes saíam maiores do que o caminho até a VPN aceitava, e os endereços do Discord só eram resolvidos uma vez, quando o túnel subia. A 2.3 usa pacotes de 1280 bytes, que passam em qualquer conexão, e resolve os endereços de novo de tempos em tempos.

Se ainda acontecer, veja se o seu `.conf` tem uma linha `MTU`: ela vale mais que a do programa. Apague a linha e importe o arquivo de novo. Persistindo, troque de servidor, porque os gratuitos às vezes ficam cheios.
</details>

<details>
<summary><strong>A janela mostra "O Discord ainda vê o Brasil"</strong></summary>
<br>

O túnel está ligado, mas o servidor escolhido não tirou você do Brasil. Gere um arquivo com um servidor de outro país e troque em **Trocar de servidor**.
</details>

<details>
<summary><strong>Apareceu "não é uma configuração WireGuard válida"</strong></summary>
<br>

O arquivo está incompleto ou não é de WireGuard. Arquivo de OpenVPN (`.ovpn`) não serve. Gere de novo no site da VPN, na opção de WireGuard.
</details>

<details>
<summary><strong>Apareceu que a permissão de administrador foi negada</strong></summary>
<br>

O aviso do Windows foi respondido com Não ou fechado. Clique em Ativar de novo e responda Sim. Se a sua conta não for administradora, o Windows pede a senha de uma que seja.
</details>

<details>
<summary><strong>Apareceu "não consegui criar o adaptador de rede do túnel"</strong></summary>
<br>

O Windows recusou o driver ou o adaptador. Antivírus com proteção de rede costuma ser o motivo: adicione o `DiscordGoLiveBypass.exe` de Arquivos de Programas às exceções. Outro app de VPN ligado ao mesmo tempo também pode atrapalhar; desligue-o e tente de novo.
</details>

<details>
<summary><strong>O login do Proton não entra</strong></summary>
<br>

Confira primeiro se o e-mail e a senha entram em [account.proton.me](https://account.proton.me). Três mensagens têm outra causa:

Se aparecer que **o Proton não aceitou a senha ou o código de verificação**, comece pelo código: ele vale 30 segundos, e o relógio do celular adiantado ou atrasado já basta para dar errado. O Proton não conta qual dos dois recusou.

Se aparecer que **a conta usa o modo antigo de duas senhas**, mude para o modo de uma senha em Configurações, Conta e senha, no site do Proton.

Se aparecer que **o Proton mudou o login e esta versão não consegue mais entrar na conta**, não há o que corrigir na sua conta. O programa usa a mesma porta de entrada do aplicativo oficial, e o Proton aposenta versões antigas dela de tempos em tempos. Baixe o `.conf` no site do Proton e use a aba **Tenho o arquivo .conf**, que não depende disso.
</details>

<details>
<summary><strong>Apareceu "o serviço do túnel não parou a tempo"</strong></summary>
<br>

A atualização e a remoção precisam que o serviço pare antes, e ele não parou em 30 segundos. Nada foi trocado nem apagado. Reinicie o computador e repita.
</details>

<details>
<summary><strong>Apareceu que a pasta da chave da VPN ficou depois de desinstalar</strong></summary>
<br>

O serviço e o programa saíram, mas outro programa segurava a pasta `C:\ProgramData\DiscordGoLiveBypass` na hora. Ela guarda a chave da VPN, então vale apagar: clique nela com o botão direito, em **Excluir**, e confirme como administrador.
</details>

<details>
<summary><strong>Apareceu "a instalação do Discord está incompleta"</strong></summary>
<br>

Uma atualização do Discord parou no meio e o programa não achou o que abrir. Abra o Discord uma vez pelo menu Iniciar, espere ele terminar de se atualizar e tente de novo.
</details>

<details>
<summary><strong>Apareceu "Não consegui desligar o túnel, e por isso a janela continua aberta"</strong></summary>
<br>

Você pediu para desligar e fechar, mas o serviço não respondeu. A janela fica aberta para o túnel não continuar ligado sem você saber. Tente de novo; se repetir, reinicie o computador, ou pare o serviço `DiscordGoLiveBypass` no aplicativo Serviços do Windows.
</details>

<details>
<summary><strong>Surgiu uma pasta com "suspeita" no nome em C:\ProgramData</strong></summary>
<br>

A pasta que guarda a chave da VPN precisa pertencer ao sistema ou a um administrador. Se a instalação encontra uma com o mesmo nome criada por outra conta, ela não a usa: muda o nome para `DiscordGoLiveBypass.suspeita-` seguido da data e cria outra. Se foi você quem criou a antiga, pode apagá-la.
</details>

<details>
<summary><strong>O Go Live continua bloqueado ou dá Erro 2012</strong></summary>
<br>

Confira três coisas. Plugin de bypass ativo no Vencord ou BetterDiscord mexe na conexão depois que o Discord abre e pode desfazer o túnel: desative e tente de novo. Quem assiste também precisa estar com o Go Live liberado, por este programa ou por uma VPN. E o `Validar-rota.ps1`, que vem no `.zip`, mostra o modo do túnel e por onde cada parte do Discord está saindo.

No modo **Só o Go Live**, com a transmissão aberta, a linha **Transmissões agora**, no cartão do servidor, tem que mostrar pelo menos 1. Se ela fica em 0, o serviço não viu a transmissão no registro do Discord, e ela saiu pela sua conexão. Isso acontece com o Discord no navegador. Troque para **O Discord inteiro** e, se resolver, abra uma issue contando qual Discord você usa.

Se a transmissão abre, mas quem assiste fica carregando, olhe as linhas de servidor de mídia no resultado do script. Se uma delas aparece em vermelho, o Discord mudou os servidores de mídia de lugar de novo e o túnel ainda não conhece a faixa nova: abra uma issue com esse resultado.
</details>

<details>
<summary><strong>A câmera não abre para quem assiste</strong></summary>
<br>

No modo **Só o Go Live**, é esperado. A câmera viaja na mesma conexão da voz, e o Discord decide se ela pode ser vista na hora em que essa conexão nasce, pelo IP de onde ela vem. Trocar o caminho no meio da chamada não muda a decisão. Para usar a câmera, troque para **O Discord inteiro** nas configurações, saia da chamada e entre de novo.
</details>

<details>
<summary><strong>A voz continua num servidor dos Estados Unidos</strong></summary>
<br>

A região da chamada é escolhida por quem entra primeiro. Se essa pessoa está com o Discord inteiro numa VPN, seja por uma VPN comum, pelo modo **O Discord inteiro** ou por uma versão anterior deste programa, a chamada cai nos Estados Unidos e a sua voz vai junto, mesmo saindo pela sua conexão.

Logo depois de atualizar da 2.1, o Discord também pode guardar o teste de latência antigo, feito pela VPN. Feche o Discord pela bandeja, em **Sair**, e abra de novo. Se a primeira chamada ainda cair longe, feche e abra mais uma vez.
</details>

<details>
<summary><strong>Como mandar informação útil numa issue</strong></summary>
<br>

Com o Discord aberto, clique com o botão direito no `Validar-rota.ps1`, escolha **Executar com o PowerShell** e cole o resultado na issue, junto de um print da janela. Nada ali mostra a chave da VPN nem o IP da sua casa. O registro da janela fica em `%APPDATA%\DiscordGoLiveBypass\janela.log`.
</details>

### Segurança e risco

<details>
<summary><strong>É seguro?</strong></summary>
<br>

O que entra no túnel passa pelo servidor da VPN que você escolheu, criptografado pelo WireGuard até lá. A chave fica só no seu computador, numa pasta que só o sistema e os administradores leem. A janela só entrega a chave ao serviço depois de conferir que o canal entre os dois pertence mesmo ao sistema, e nada no programa mostra ou registra a chave, nem em mensagem de erro.
</details>

<details>
<summary><strong>Vou tomar ban?</strong></summary>
<br>

O programa muda a rota da sua conexão, não modifica o Discord nem automatiza nada. É o mesmo que usar uma VPN, coisa que muita gente faz sem problema. Ainda assim não existe garantia, e a decisão é sua.
</details>

<details>
<summary><strong>Meu antivírus reclamou</strong></summary>
<br>

Programa novo, sem assinatura digital, que instala um serviço e cria adaptador de rede: é o retrato do que antivírus desconfia. O código está todo aqui, o binário sai do GitHub Actions com log público e cada release traz as somas SHA256.
</details>

## Como funciona por dentro

Um executável só faz três papéis. Aberto normalmente, é a janela, feita com o [Wails](https://wails.io): HTML e JavaScript simples, desenhados pelo navegador embutido do Windows (WebView2), e o resto em Go. Com `-service`, é o serviço do Windows que mantém o túnel. E com `-install` ou `-uninstall`, é o passo que a janela roda com administrador para instalar ou remover esse serviço. O resultado volta para a janela por um canal próprio, criado só para aquela vez.

O serviço roda como sistema a partir de Arquivos de Programas, onde só administrador escreve. Ele cria um adaptador com o driver WireGuardNT e põe nele rotas para endereços do Discord. Rota mais específica vence a rota padrão, então só esse tráfego entra no túnel, e o Windows escolhe isso sozinho para qualquer programa, inclusive o motor de mídia nativo do Discord.

O Discord usa quatro faixas: `162.159.128.0/20`, um trecho da Cloudflare com gateway, API, CDN e o teste de latência, `104.29.128.0/18`, outro trecho da Cloudflare, onde ficam hoje os servidores de voz e vídeo, e `66.22.192.0/18` e `195.62.89.0/24`, os blocos próprios do Discord, onde a voz ficava até setembro de 2026, mais os equivalentes em IPv6. Os blocos próprios aparecem no registro do RIPE com o nome do Discord; o trecho da voz não aparece em registro nenhum, e quem mostra é o log do próprio cliente, com o IP de cada servidor de mídia a que ele conecta. No modo **O Discord inteiro**, as quatro faixas vão para o túnel.

No modo **Só o Go Live**, vai só o trecho `162.159.128.0/20` e o equivalente em IPv6, recortados. O serviço resolve na hora os nomes da CDN, das imagens e do teste de latência e tira do túnel os endereços deles, quebrando o trecho em blocos menores em volta de cada um. Um endereço que também atende o gateway ou a API nunca sai, mesmo que outro nome aponte para ele, e se o gateway aparecer num endereço fora do trecho, esse endereço entra sozinho. Os servidores de voz e vídeo ficam fora, e cada transmissão entra sozinha: o serviço acompanha o `renderer_js.log` do Discord, vê a linha em que ele anuncia a transmissão e depois a conexão ao servidor de mídia dela, e põe no túnel uma rota só para aquele IP, que sai quando a transmissão fecha. Entre o anúncio e a conexão passam uns 0,4 segundo, pouco para ler o arquivo e mexer na rota com segurança. Por isso, assim que a transmissão é anunciada, as faixas de mídia inteiras entram no túnel, menos o servidor da voz em uso, e saem quando o IP certo aparece ou depois de 10 segundos.

O Phoenix, o cliente novo do Discord, escreve outro registro, o `libdiscord.log`, com um JSON por linha, e nele o endereço da transmissão só aparece depois do primeiro pacote. Ali a ordem se inverte: descoberto o servidor da voz, as faixas de mídia vão para o túnel, menos ele, e ficam até a chamada acabar. Se nenhum Discord instalado escreve um registro que o serviço saiba ler, ou se algum deles não abre, ele passa a usar o modo **O Discord inteiro**, que não depende de registro.

O túnel também pode ligar no meio de uma chamada. A voz e as transmissões já abertas ficam onde estavam, porque a decisão do Discord sobre elas já foi tomada e mudar o caminho só arriscaria derrubá-las. As próximas entram.

Os endereços dos nomes do Discord mudam, e o serviço os resolve de novo a cada meia hora, ou a cada 15 segundos enquanto faltar algum. O adaptador usa pacotes de até 1280 bytes quando o `.conf` não diz outro tamanho, porque um pacote maior que o caminho até a VPN some sem aviso e trava páginas e imagens pela metade.

Trocar de modo, ou abrir e fechar uma transmissão, mexe só nas rotas que mudaram. O adaptador continua de pé, porque recriá-lo derrubaria o gateway, que reconectaria pela sua conexão antes de o túnel voltar.

As rotas só entram depois que o servidor da VPN responde ao primeiro handshake, e saem se ele passar três minutos sem responder. Conta só o tempo com o computador acordado: voltar de uma noite suspenso não é o servidor fora do ar. Um servidor fora do ar nunca deixa o Discord sem conexão: no máximo sem Go Live, até ele voltar.

Uma conexão TCP que já existia quando as rotas entram continua pela placa de rede de antes. A cada poucos segundos o serviço olha as conexões dos Discords abertos até o gateway e a API, e se alguma sai de um endereço que não é o do túnel, a janela pede para reiniciar aquele Discord. A conta fica só nesses endereços porque o resto do Discord sai direto de propósito no modo **Só o Go Live**.

Iniciar com o Windows mexe em duas coisas, e as duas andam juntas. Uma é o tipo de início do serviço, automático ou manual, que o próprio serviço troca quando a janela pede. A outra é uma entrada em `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, no registro de quem instalou, que abre a janela com `-bandeja` ao entrar na conta: ela nasce escondida, só com o ícone, e aparece por inteiro se a bandeja não estiver disponível. Sem a entrada, o túnel ficaria ligado sem nada na tela, e é por isso que a janela não liga uma coisa sem a outra. Se a entrada for desligada no Gerenciador de Tarefas, a janela vê a marca que ele deixa e passa o serviço para manual. Com o serviço em início manual, quem o põe de pé é a janela, sem administrador: a instalação dá ao dono o direito de iniciar o serviço e de consultá-lo, e parar ou reconfigurar continuam só com o sistema e os administradores.

A janela e o serviço conversam por um named pipe que só aceita o sistema, os administradores e o usuário que instalou. Antes de mandar a chave da VPN, a janela confere que o dono do pipe é o sistema, para nenhum outro programa poder se passar pelo serviço. A pessoa pode ler e escrever no pipe, mas não abrir outra ponta dele, que nasceria com o mesmo dono. A pasta da chave é refeita a cada instalação: numa pasta que já existia, dono e permissões certos não garantem que ninguém ficou com ela aberta. Para mostrar o país, a janela pergunta ao gateway do Discord, em `gateway.discord.gg/cdn-cgi/trace`, com que IP e de que país você chega. É o IP do gateway que decide o que a conta pode fazer, e o pedido faz o mesmo caminho que o app.

O login do Proton roda na janela, sem administrador. Ele faz o SRP com a [biblioteca do próprio Proton](https://github.com/ProtonMail/go-srp), escolhe na lista do Proton o servidor gratuito de menor pontuação fora do Brasil, gera um par de chaves Ed25519, pede um certificado para a chave pública e deriva dela a chave X25519 que o WireGuard usa, a mesma conta que a biblioteca de VPN do Proton faz. A configuração vai para o serviço pelo mesmo pipe de um arquivo importado e não passa pelo disco do usuário. A verificação do Proton se recusa a ser mostrada dentro de outra página, mas foi feita para rodar num WebView2, então abre numa janela própria, num processo separado: se algo der errado ali, só a janelinha fecha.

## Compilar do código-fonte

Precisa do [Go](https://go.dev/dl/). No PowerShell, na pasta do projeto:

```
.\Compilar.ps1
```

É o mesmo script que a release usa: baixa o WireGuardNT do site oficial, confere o hash, embute o driver, o ícone e a identificação no executável e compila com as tags que o Wails pede. Não precisa do Node nem do CLI do Wails: a página da janela é HTML, CSS e JavaScript sem etapa de build.

| arquivo | conteúdo |
| --- | --- |
| `main_windows.go` | escolhe entre janela, serviço, instalação e remoção |
| `gui_windows.go` | métodos que a página chama, preferências, tema e o início com o Windows visto pela janela |
| `startup_windows.go` | a entrada da janela no Iniciar do Windows e a marca do Gerenciador de Tarefas |
| `frontend/` | a página da janela |
| `tray_windows.go` | ícone na bandeja, direto na API do Windows |
| `service_windows.go` | serviço, instalação e remoção |
| `datadir_windows.go` | a pasta protegida da configuração e a gravação de arquivos dentro dela |
| `result_windows.go` | como o passo com administrador conta à janela o que aconteceu |
| `engine_windows.go` | adaptador WireGuardNT, rotas e acompanhamento do handshake |
| `state.go` | quando pôr e tirar as rotas, em funções puras |
| `outside_windows.go` | quais Discords abertos continuam conectados por fora do túnel |
| `split.go` | leitura das linhas de transmissão do registro do Discord e as rotas que saem delas |
| `phoenix.go` | o mesmo para o registro do Phoenix |
| `watch.go` | acompanhamento do registro, linha a linha, e aviso ao túnel quando as rotas mudam |
| `logtail_windows.go` | leitura dos registros sem travar o Discord, inclusive quando ele troca de arquivo |
| `ipc.go`, `ipc_windows.go` | canal entre a janela e o serviço |
| `wgconf_windows.go` | leitura e validação do `.conf`, sem expor a chave |
| `routes.go` | faixas de IP do Discord, as rotas de cada modo e resolução dos domínios |
| `trace.go` | país e IP que o Discord enxerga |
| `wgfile.go` | busca do `.conf` nos Downloads e a validade dele |
| `discord.go` | detecção da instalação e abertura do Discord |
| `elevate_windows.go` | pedido de administrador e lista de processos |
| `update.go` | consulta da última release no GitHub |
| `proton.go` | login no Proton, lista de servidores, certificado e montagem da configuração |
| `gui_proton_windows.go` | o login do Proton visto pela janela |
| `verification_windows.go` | janelinha da verificação do Proton, com um WebView2 só dela |
| `ferramentas/janela` | prévia da página no navegador e os testes do `app.js` |

Os testes rodam sem rede e sem administrador. Os da página pedem o [Node](https://nodejs.org) e são pulados se ele não estiver instalado:

```
go test ./...
```

Três grupos mexem em coisa de verdade e só rodam quando pedidos: `DGLB_REDE=1` consulta o Discord e o Proton, `DGLB_JANELA=1` abre a janelinha da verificação com uma página de teste e `DGLB_BANDEJA=1` põe um ícone de teste na bandeja.

Para mexer no visual sem instalar nada, `go run ./ferramentas/janela` serve a página em `http://localhost:5173` com um serviço de mentira. O endereço escolhe o estado, como em `?tela=painel&estado=sem_resposta&tema=claro`; as opções estão no começo do `ferramentas/janela/previa.js`.

## Créditos

A ideia de passar o Discord inteiro por um túnel WireGuard, em vez de só o gateway por um proxy, veio do **[GoLiveBypass](https://github.com/bezumiya/GoLiveBypass)**, que resolve o mesmo problema com interface gráfica e plugin para Vencord. Este projeto faz por fora, sem tocar na instalação do Discord. Por isso a licença aqui é a mesma dele, GPL-3.0.

O caminho do login no Proton, com os endereços da API, os códigos de erro e o formato do certificado, segue o **[protonvpn-wg-confgen](https://github.com/hatemosphere/protonvpn-wg-confgen)**, também GPL-3.0.

O túnel usa o driver WireGuardNT e as bibliotecas `wireguard-windows` e `wireguard-go`, da WireGuard LLC, a janela usa o Wails e o login usa o `go-srp` do Proton, cada um sob a sua licença. A do driver vai junto no `.zip`, em `LICENCA-WireGuardNT.txt`. WireGuard é marca registrada de Jason A. Donenfeld, e este projeto não tem relação com ele.
