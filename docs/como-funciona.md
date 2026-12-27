# Como funciona por dentro

Este texto é para quem quer entender ou mexer no programa. Para usar, o [README](../README.md) basta.

## Por que um túnel, e não um proxy

As primeiras versões abriam o Discord apontando para um proxy gratuito. Isso liberava os botões, mas desviava só o gateway, a API e o resto do HTTP. Voz e vídeo saem por outro caminho, o motor de mídia nativo, em UDP, que ignora o proxy e continuava saindo do IP brasileiro. No começo de setembro de 2026 o Discord passou a recusar essa combinação: a transmissão liberava, mas quem tentava assistir caía em "Stream failed to start", **Erro 2012**, que é o tempo limite de 20 segundos esperando o primeiro quadro de vídeo.

Desde a 2.0 o programa liga um túnel WireGuard, que leva UDP também. Até a 2.1 ele levava o Discord inteiro, e isso tinha um preço: a voz ia até o servidor da VPN e voltava, passando de 200 ms com o Proton gratuito nos Estados Unidos, e a chamada caía num servidor de lá, porque o Discord escolhe a região pelo IP de quem pergunta. Nos testes da 2.2, a transmissão abriu para quem assistia com só o gateway, a API e a conexão da própria transmissão saindo pela VPN. É por isso que esse virou o padrão.

O programa não traz uma chave de VPN embutida. Uma chave dividida entre milhares de pessoas derruba a conexão de todas (o WireGuard trata cada chave como um aparelho só) e ainda poria o tráfego de todo mundo na conta de uma pessoa.

## Os dois modos

**Só o Go Live** é o padrão. Pelo túnel vão o gateway e a API do Discord, que é onde ele decide o que a conta pode fazer, e cada transmissão, só enquanto ela está aberta, seja a sua ou uma que você está assistindo. O texto das mensagens usa as conexões do gateway e da API e não dá para separar, então ele também vai. A voz, os anexos e as imagens seguem pela sua conexão, sem atraso, e a chamada fica num servidor do Brasil quando é você quem entra primeiro. A câmera não abre para quem assiste, porque ela viaja na mesma conexão da voz e o Discord decide o bloqueio na hora em que essa conexão nasce.

**O Discord inteiro** funciona como até a 2.1: tudo do Discord passa pelo túnel. A câmera volta a funcionar, mas a voz faz a volta até o servidor da VPN e ganha esse atraso.

A troca vale na hora para o túnel, mas uma chamada em andamento continua do jeito que entrou. Depois de trocar, saia e entre de novo na chamada.

## O programa

Um executável só faz três papéis. Aberto normalmente, é a janela, feita com o [Wails](https://wails.io): HTML e JavaScript simples, desenhados pelo navegador embutido do Windows (WebView2), e o resto em Go. Com `-service`, é o serviço do Windows que mantém o túnel. E com `-install` ou `-uninstall`, é o passo que a janela roda com administrador para instalar ou remover esse serviço. O resultado volta para a janela por um canal próprio, criado só para aquela vez.

O serviço roda como sistema a partir de Arquivos de Programas, onde só administrador escreve. Ele cria um adaptador com o driver WireGuardNT e põe nele rotas para endereços do Discord. Rota mais específica vence a rota padrão, então só esse tráfego entra no túnel, e o Windows escolhe isso sozinho para qualquer programa, inclusive o motor de mídia nativo do Discord.

## O que entra no túnel

O Discord usa quatro faixas: `162.159.128.0/20`, um trecho da Cloudflare com gateway, API, CDN e o teste de latência, `104.29.128.0/18`, outro trecho da Cloudflare, onde ficam hoje os servidores de voz e vídeo, e `66.22.192.0/18` e `195.62.89.0/24`, os blocos próprios do Discord, onde a voz ficava até setembro de 2026, mais os equivalentes em IPv6. Os blocos próprios aparecem no registro do RIPE com o nome do Discord; o trecho da voz não aparece em registro nenhum, e quem mostra é o log do próprio cliente, com o IP de cada servidor de mídia a que ele conecta. No modo **O Discord inteiro**, as quatro faixas vão para o túnel.

No modo **Só o Go Live**, vai só o trecho `162.159.128.0/20` e o equivalente em IPv6, recortados. O serviço resolve na hora os nomes da CDN, das imagens e do teste de latência e tira do túnel os endereços deles, quebrando o trecho em blocos menores em volta de cada um. Um endereço que também atende o gateway ou a API nunca sai, mesmo que outro nome aponte para ele, e se o gateway aparecer num endereço fora do trecho, esse endereço entra sozinho. Os servidores de voz e vídeo ficam fora, e cada transmissão entra sozinha: o serviço acompanha o `renderer_js.log` do Discord, vê a linha em que ele anuncia a transmissão e depois a conexão ao servidor de mídia dela, e põe no túnel uma rota só para aquele IP, que sai quando a transmissão fecha. Entre o anúncio e a conexão passam uns 0,4 segundo, pouco para ler o arquivo e mexer na rota com segurança. Por isso, assim que a transmissão é anunciada, as faixas de mídia inteiras entram no túnel, menos o servidor da voz em uso, e saem quando o IP certo aparece ou depois de 10 segundos.

O Phoenix, o cliente novo do Discord, escreve outro registro, o `libdiscord.log`, com um JSON por linha, e nele o endereço da transmissão só aparece depois do primeiro pacote. Ali a ordem se inverte: descoberto o servidor da voz, as faixas de mídia vão para o túnel, menos ele, e ficam até a chamada acabar. Se nenhum Discord instalado escreve um registro que o serviço saiba ler, ou se algum deles não abre, ele passa a usar o modo **O Discord inteiro**, que não depende de registro.

O túnel também pode ligar no meio de uma chamada. A voz e as transmissões já abertas ficam onde estavam, porque a decisão do Discord sobre elas já foi tomada e mudar o caminho só arriscaria derrubá-las. As próximas entram.

Os endereços dos nomes do Discord mudam, e o serviço os resolve de novo a cada meia hora, ou a cada 15 segundos enquanto faltar algum. O adaptador usa pacotes de até 1280 bytes quando o `.conf` não diz outro tamanho, porque um pacote maior que o caminho até a VPN some sem aviso e trava páginas e imagens pela metade.

Trocar de modo, ou abrir e fechar uma transmissão, mexe só nas rotas que mudaram. O adaptador continua de pé, porque recriá-lo derrubaria o gateway, que reconectaria pela sua conexão antes de o túnel voltar.

## Quando as rotas entram e saem

As rotas só entram depois que o servidor da VPN responde ao primeiro handshake, e saem se ele passar três minutos sem responder. Conta só o tempo com o computador acordado: voltar de uma noite suspenso não é o servidor fora do ar. Um servidor fora do ar nunca deixa o Discord sem conexão: no máximo sem Go Live, até ele voltar.

Uma conexão TCP que já existia quando as rotas entram continua pela placa de rede de antes. A cada poucos segundos o serviço olha as conexões dos Discords abertos até o gateway e a API, e se alguma sai de um endereço que não é o do túnel, a janela pede para reiniciar aquele Discord. A conta fica só nesses endereços porque o resto do Discord sai direto de propósito no modo **Só o Go Live**.

## A leitura do registro do Discord

No modo **Só o Go Live**, é pelo registro que o serviço sabe a hora de pôr uma transmissão no túnel: o Discord anota no `renderer_js.log`, dentro de `%APPDATA%\discord\logs` (ou `discordptb` e `discordcanary`), quando vai abrir uma transmissão e a que servidor de mídia conectou. O Phoenix anota as chamadas no `libdiscord.log`, em `%LOCALAPPDATA%\Discord\phoenix\logs`. Quando o túnel liga, ele lê o que já está escrito, para saber se há uma chamada aberta, e depois acompanha esses arquivos enquanto eles crescem. Só essas linhas interessam. O Phoenix guarda a pasta dele só para a sua conta, sem deixar nem o sistema entrar, e o serviço abre o arquivo com o direito de backup do Windows, que só serve para ler. Nada deles é guardado nem sai do computador. No registro do próprio serviço fica só a hora em que cada transmissão abre e fecha e o servidor do Discord que ela usou.

No modo **O Discord inteiro**, o registro não é usado para nada.

## Iniciar com o Windows

Iniciar com o Windows mexe em duas coisas, e as duas andam juntas. Uma é o tipo de início do serviço, automático ou manual, que o próprio serviço troca quando a janela pede. A outra é uma entrada em `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, no registro de quem instalou, que abre a janela com `-bandeja` ao entrar na conta: ela nasce escondida, só com o ícone, e aparece por inteiro se a bandeja não estiver disponível. Sem a entrada, o túnel ficaria ligado sem nada na tela, e é por isso que a janela não liga uma coisa sem a outra. Se a entrada for desligada no Gerenciador de Tarefas, a janela vê a marca que ele deixa e passa o serviço para manual. Com o serviço em início manual, quem o põe de pé é a janela, sem administrador: a instalação dá ao dono o direito de iniciar o serviço e de consultá-lo, e parar ou reconfigurar continuam só com o sistema e os administradores.

## A chave da VPN

A janela e o serviço conversam por um named pipe que só aceita o sistema, os administradores e o usuário que instalou. Antes de mandar a chave da VPN, a janela confere que o dono do pipe é o sistema, para nenhum outro programa poder se passar pelo serviço. A pessoa pode ler e escrever no pipe, mas não abrir outra ponta dele, que nasceria com o mesmo dono. A pasta da chave é refeita a cada instalação: numa pasta que já existia, dono e permissões certos não garantem que ninguém ficou com ela aberta. Para mostrar o país, a janela pergunta ao gateway do Discord, em `gateway.discord.gg/cdn-cgi/trace`, com que IP e de que país você chega. É o IP do gateway que decide o que a conta pode fazer, e o pedido faz o mesmo caminho que o app.

A chave fica só no seu computador, numa pasta que só o sistema e os administradores leem. A janela só entrega a chave ao serviço depois de conferir que o canal entre os dois pertence mesmo ao sistema, e nada no programa mostra ou registra a chave, nem em mensagem de erro.

## O login do Proton

O login do Proton roda na janela, sem administrador. Ele faz o SRP com a [biblioteca do próprio Proton](https://github.com/ProtonMail/go-srp), escolhe na lista do Proton o servidor gratuito de menor pontuação fora do Brasil, gera um par de chaves Ed25519, pede um certificado para a chave pública e deriva dela a chave X25519 que o WireGuard usa, a mesma conta que a biblioteca de VPN do Proton faz. A configuração vai para o serviço pelo mesmo pipe de um arquivo importado e não passa pelo disco do usuário. A verificação do Proton se recusa a ser mostrada dentro de outra página, mas foi feita para rodar num WebView2, então abre numa janela própria, num processo separado: se algo der errado ali, só a janelinha fecha.

A senha não sai do computador nem é gravada. O login usa o SRP do Proton, o mesmo do app oficial: o programa só prova ao Proton que conhece a senha, sem enviá-la. Com a sessão aberta, ele gera um par de chaves, pede ao Proton um certificado para a chave pública, monta a configuração e encerra a sessão na hora. O que fica é só a configuração, igual à que o site entregaria, guardada na pasta protegida do serviço.

Uma ressalva honesta: o Proton não tem uma API pública para programas de terceiros. O programa fala com a mesma API do app oficial para Linux e se apresenta como ele, como fazem outras ferramentas da comunidade. Se um dia o Proton mudar isso, o login para de funcionar até sair uma versão nova, e o caminho do arquivo `.conf` baixado no site continua valendo.

## O que fica no computador

Um serviço chamado `DiscordGoLiveBypass`, o programa em `C:\Program Files\DiscordGoLiveBypass`, um atalho no menu Iniciar e o adaptador de rede do túnel, com o driver WireGuardNT. A configuração da VPN, com a chave, fica em `C:\ProgramData\DiscordGoLiveBypass`, numa pasta que só o sistema e os administradores leem. O tema e as outras escolhas da janela ficam em `%APPDATA%\DiscordGoLiveBypass`. Com **Iniciar com o Windows** ligado, há também uma entrada no Iniciar do Windows da sua conta, a mesma que aparece no Gerenciador de Tarefas.

**Desinstalar**, no canto de baixo da janela, remove tudo isso, inclusive o driver, e o arquivo da VPN que a 2.0 guardava na sua conta. Sobra só `%APPDATA%\DiscordGoLiveBypass.exe`, o cache do navegador embutido que desenha a janela, que o Windows mantém em uso até ela fechar. Não tem nada seu ali, e dá para apagar. A cópia do programa que faz a remoção, em `C:\Windows\Temp`, sai sozinha quando o Windows reiniciar.

## Conferir o arquivo que você baixou

O binário não é montado na máquina de ninguém: o GitHub Actions compila a partir deste código, com log público na aba **Actions**, e cada release traz um `SHA256SUMS.txt` gerado no mesmo build. Para conferir o que você baixou:

```
Get-FileHash DiscordGoLiveBypass.exe -Algorithm SHA256
```

Se não bater com a linha correspondente do `SHA256SUMS.txt`, apague o arquivo. E quem preferir não confiar em binário nenhum pode [compilar](../CONTRIBUTING.md#rodando-o-projeto), com um comando só.

Dentro do executável vai o driver WireGuardNT, o mesmo que o cliente oficial do WireGuard para Windows usa, sem nenhuma modificação. Ele é baixado no build do site oficial e só entra se o hash bater com o que o próprio cliente oficial fixa, e vem assinado pela WireGuard LLC.

Ao abrir, a janela consulta a API pública do GitHub só para saber se existe uma versão mais nova, e mostra um aviso quando existe. Ela nunca baixa nem troca nada sozinha. Nada é enviado nessa consulta, nem identificador nem informação da máquina.
