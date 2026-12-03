const server_input = document.getElementById("server")
const metricas_p = document.getElementById("metricas")


async function metricar(){
    try{    
        const resposta = await fetch(`${server_input.value}/metricas`);
        if (!resposta.ok) {
            throw new Error(resposta.status);
        }
        const dados = await resposta.json();
        metricas_p.textContent = JSON.stringify(dados, null, 2);
        console.log(dados);
    }catch (e) {
        console.log(e)
    }
}
setInterval(metricar, 30);