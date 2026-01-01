var socket=new WebSocket("ws://localhost:8000/socket")
window.onload = function(){
    llenarMenu()
    listar()
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

socket.onmessage=function(e){
    var data = e.data
    if(data == "guardarpais" || data == "eliminarpais"){ 
        setTimeout(() => {
            listar()
        },100)
    }
}

function listar() {
    pintar("/listarpais",["Id Pais","Nombre","Capital"],
        ["Idpais","Nombre","Capital"],"divTabla",true,true,"Idpais");
}

function FiltrarPais() {
    var nombre = document.getElementById("txtnombrebuscar").value;
    if(nombre == "") {
        listar()
    } else {
    pintar("/filtrarpais/"+nombre,["Id Pais","Nombre","Capital"],
        ["Idpais","Nombre","Capital"],"divTabla",true,true,"Idpais");
    }
}

function Recuperar(id){

    fetchGet("/obtenerpais/"+id,function(res){
        sets(["txtidpais","txtnombre","txtcapital"],
            [res.Idpais,res.Nombre,res.Capital]
        )
    })
}

function GuardarDatos(){
   var objetopais = {
        Idpais:get("txtidpais")=="" ? 0 : get("txtidpais") * 1,
        Nombre:get("txtnombre"),
        Capital:get("txtcapital")
   }
   fetchPost("/guardarpais",objetopais,true,function(){
      alerta()
      document.getElementById("btncerrar").click()
      socket.send("guardarpais")
   })
}

function Eliminar(id){
    fetchDelete("/pais/eliminar/"+id,true,function(){
        alerta()
        socket.send("eliminarpais")
    })
}
