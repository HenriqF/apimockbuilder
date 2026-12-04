const server_input = document.getElementById("server")
const metricas_p = document.getElementById("metricas")

const texto_ms = [];
const ms = [];
const chart = new Chart("myChart", {
    type: "line",
    data: {
        labels: texto_ms,
        datasets: [{
            label: "LATENCIA MICROSEGUNDOS",
            fill: false,
            backgroundColor: "#ff0000",
            borderColor: "#ff0000",
            data: ms,
        }],
    }
});

async function graficar(lista){
    ms.length = 0
    ms.push(...lista)
    texto_ms.length = 0
    texto_ms.push(...lista)

    chart.update()

}

async function metricar(){
    try{    
        const resposta = await fetch(`${server_input.value}/metricas`);
        if (!resposta.ok) {
            throw new Error(resposta.status);
        }
        const dados = await resposta.json();
        metricas_p.textContent = JSON.stringify(dados, null, 2);
        graficar(dados["/health"]["TemposDeResposta"]);
    }catch (e) {
        console.log(e)
    }
}
setInterval(metricar, 30);
