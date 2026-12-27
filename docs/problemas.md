# Problemas e mensagens

Procure aqui o texto que apareceu na janela. Se nada resolver, a última parte mostra [o que mandar numa issue](#como-mandar-informação-útil-numa-issue).

## Transmissão, câmera e voz

### O Go Live continua bloqueado ou dá Erro 2012

Confira três coisas. Plugin de bypass ativo no Vencord ou BetterDiscord mexe na conexão depois que o Discord abre e pode desfazer o túnel: desative e tente de novo. Quem assiste também precisa estar com o Go Live liberado, por este programa ou por uma VPN. E o `Validar-rota.ps1`, que vem no `.zip`, mostra o modo do túnel e por onde cada parte do Discord está saindo.

No modo **Só o Go Live**, com a transmissão aberta, a linha **Transmissões agora**, no cartão do servidor, tem que mostrar pelo menos 1. Se ela fica em 0, o serviço não viu a transmissão no registro do Discord, e ela saiu pela sua conexão. Isso acontece com o Discord no navegador. Troque para **O Discord inteiro** e, se resolver, abra uma issue contando qual Discord você usa.

Se a transmissão abre, mas quem assiste fica carregando, olhe as linhas de servidor de mídia no resultado do script. Se uma delas aparece em vermelho, o Discord mudou os servidores de mídia de lugar de novo e o túnel ainda não conhece a faixa nova: abra uma issue com esse resultado.

No Phoenix, o cliente novo do Discord, há um caso raro: se o Discord puser a transmissão no mesmo servidor da voz, ela sai pela sua conexão e não abre para quem assiste. Use **O Discord inteiro**.

### A câmera não abre para quem assiste

No modo **Só o Go Live**, é esperado. A câmera viaja na mesma conexão da voz, e o Discord decide se ela pode ser vista na hora em que essa conexão nasce, pelo IP de onde ela vem. Trocar o caminho no meio da chamada não muda a decisão. Para usar a câmera, troque para **O Discord inteiro** nas configurações, saia da chamada e entre de novo.

### A voz continua num servidor dos Estados Unidos

A região da chamada é escolhida por quem entra primeiro. Se essa pessoa está com o Discord inteiro numa VPN, seja por uma VPN comum, pelo modo **O Discord inteiro** ou por uma versão anterior deste programa, a chamada cai nos Estados Unidos e a sua voz vai junto, mesmo saindo pela sua conexão.

Logo depois de atualizar da 2.1, o Discord também pode guardar o teste de latência antigo, feito pela VPN. Feche o Discord pela bandeja, em **Sair**, e abra de novo. Se a primeira chamada ainda cair longe, feche e abra mais uma vez.

### As mensagens ou as imagens param de carregar com o túnel ligado

Veja se o seu `.conf` tem uma linha `MTU`: ela vale mais que a do programa, que usa pacotes de 1280 bytes para passar em qualquer conexão. Apague a linha e importe o arquivo de novo. Persistindo, troque de servidor, porque os gratuitos às vezes ficam cheios.

## O que a janela diz sobre o túnel

### Falta reiniciar o Discord

O Discord já estava conectado quando o túnel ligou, e uma conexão aberta não muda de caminho no meio. Enquanto ele não reconecta, o Go Live continua bloqueado, mesmo com o túnel funcionando. Clique em **Reiniciar o Discord**: só o Discord que está de fora reinicia, e a chamada em andamento cai. O aviso some sozinho se ele reconectar por conta própria.

### Servidor sem resposta

O servidor da VPN parou de responder. Enquanto isso, o serviço tira o Discord do túnel, para ele continuar funcionando, só sem Go Live. Quando o servidor volta, o túnel volta sozinho. Se demorar, clique em **Trocar de servidor** e use outro.

Se a mensagem disser que a configuração do Proton venceu, esperar não adianta: o Proton deixou de aceitar aquele arquivo. Gere outro do mesmo jeito que gerou o primeiro.

### O Discord ainda vê o Brasil

O túnel está ligado, mas o servidor escolhido não tirou você do Brasil. Gere um arquivo com um servidor de outro país e troque em **Trocar de servidor**.

### Ainda não achei o registro do Discord

O modo **Só o Go Live** precisa ler o registro do Discord para saber quando uma transmissão abre. Se nenhum Discord instalado nesta conta tem um registro que o serviço saiba ler, ele leva o Discord inteiro pela VPN, para o Go Live não ficar bloqueado. Abra o Discord uma vez, desligue o túnel e ligue de novo.

### Não consegui desligar o túnel, e por isso a janela continua aberta

Você pediu para desligar e fechar, mas o serviço não respondeu. A janela fica aberta para o túnel não continuar ligado sem você saber. Tente de novo; se repetir, reinicie o computador, ou pare o serviço `DiscordGoLiveBypass` no aplicativo Serviços do Windows.

### A instalação do Discord está incompleta

Uma atualização do Discord parou no meio e o programa não achou o que abrir. Abra o Discord uma vez pelo menu Iniciar, espere ele terminar de se atualizar e tente de novo.

## Proton e arquivo da VPN

### O login do Proton não entra

Confira primeiro se o e-mail e a senha entram em [account.proton.me](https://account.proton.me). Três mensagens têm outra causa:

Se aparecer que **o Proton não aceitou a senha ou o código de verificação**, comece pelo código: ele vale 30 segundos, e o relógio do celular adiantado ou atrasado já basta para dar errado. O Proton não conta qual dos dois recusou.

Se aparecer que **a conta usa o modo antigo de duas senhas**, mude para o modo de uma senha em Configurações, Conta e senha, no site do Proton.

Se aparecer que **o Proton mudou o login e esta versão não consegue mais entrar na conta**, não há o que corrigir na sua conta. O programa usa a mesma porta de entrada do aplicativo oficial, e o Proton aposenta versões antigas dela de tempos em tempos. Baixe o `.conf` no site do Proton e use a aba **Tenho o arquivo .conf**, que não depende disso.

### O Proton pediu uma verificação

De vez em quando o Proton pede para confirmar que é você, com um CAPTCHA ou com um código enviado por e-mail. A página oficial dele abre numa janelinha separada. Resolvido ali, a janelinha fecha sozinha e o login continua de onde parou.

Se aparecer que essa verificação só dá para fazer no site, entre uma vez em [account.proton.me](https://account.proton.me) por este mesmo computador e tente de novo, ou baixe o `.conf` no site.

### Não é uma configuração WireGuard válida

O arquivo está incompleto ou não é de WireGuard. Arquivo de OpenVPN (`.ovpn`) não serve. Gere de novo no site da VPN, na opção de WireGuard.

## Instalar, atualizar e remover

### A permissão de administrador foi negada

O aviso do Windows foi respondido com Não ou fechado. Clique em **Ativar o Go Live** de novo e responda **Sim**. Se a sua conta não for administradora, o Windows pede a senha de uma que seja.

### Não consegui criar o adaptador de rede do túnel

O Windows recusou o driver ou o adaptador. Antivírus com proteção de rede costuma ser o motivo: adicione o `DiscordGoLiveBypass.exe` de Arquivos de Programas às exceções. Outro app de VPN ligado ao mesmo tempo também pode atrapalhar; desligue-o e tente de novo.

### O serviço do túnel não parou a tempo

A atualização e a remoção precisam que o serviço pare antes, e ele não parou em 30 segundos. Nada foi trocado nem apagado. Reinicie o computador e repita.

### A pasta da chave da VPN ficou depois de desinstalar

O serviço e o programa saíram, mas outro programa segurava a pasta `C:\ProgramData\DiscordGoLiveBypass` na hora. Ela guarda a chave da VPN, então vale apagar: clique nela com o botão direito, em **Excluir**, e confirme como administrador.

### Surgiu uma pasta com "suspeita" no nome em C:\ProgramData

A pasta que guarda a chave da VPN precisa pertencer ao sistema ou a um administrador. Se a instalação encontra uma com o mesmo nome criada por outra conta, ela não a usa: muda o nome para `DiscordGoLiveBypass.suspeita-` seguido da data e cria outra. Se foi você quem criou a antiga, pode apagá-la.

## Como mandar informação útil numa issue

Com o Discord aberto, clique com o botão direito no `Validar-rota.ps1`, escolha **Executar com o PowerShell** e cole o resultado na issue, junto de um print da janela. Nada ali mostra a chave da VPN nem o IP da sua casa. O registro da janela fica em `%APPDATA%\DiscordGoLiveBypass\janela.log`.
