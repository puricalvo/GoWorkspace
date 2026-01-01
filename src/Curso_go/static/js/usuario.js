var socket=new WebSocket("ws://localhost:8000/socket")
window.onload = function(){
    listar(() => {})
    llenarMenu()
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

socket.onmessage=function(e){
    var data = e.data
    if(data == "guardarusuario" || data == "eliminarusuario"){
        setTimeout(() => {
            var indiceActual=indiceActualFuncion("tabla")
            listar(()=>{
                RecuperarPaginaActual("tabla",indiceActual)
            })
        },100)
    }else if(data=="agregartiporol" || data == "editartiporol"){
        if(document.getElementById("tablaSubPopup")){
            var propiedad = document.getElementById("tablaSubPopup")
            .getAttribute("data-id")
        if(propiedad == "Idtiporol"){
            var indiceActual=indiceActualFuncion("tablaSubPopup")
            fetchGet("/listartiporol",function(rpta){
                setTimeout(() => {
                    pintarSubPopup(rpta,["Id Tipo Rol","Nombre"],
                        ["Idtiporol","Nombre"],"Idtiporol","Nombre",true,function(){
                            RecuperarPaginaActual("tablaSubPopup",indiceActual)
                        })
                },100) 
            });
        }
    }
    }else if(data == "guardarpersona" || data == "eliminarpersona"){
        if(document.getElementById("tablaSubPopup")){
            var propiedad = document.getElementById("tablaSubPopup")
            .getAttribute("data-id")
            var indiceActual=indiceActualFuncion("tablaSubPopup")
            if(propiedad == "Idpersona"){
                fetchGet("/listarpersonasinusuario",function(rpta){
                    setTimeout(() => {
                        pintarSubPopup(rpta,["Id Persona","Nombre"],
                            ["Idpersona","Nombrecompleto"],"Idpersona",
                            "Nombrecompleto",true,function(){
                            RecuperarPaginaActual("tablaSubPopup",indiceActual) 
                            })
                    },100)
            
                });
            }
        }
    }
}

function listar(callback) {
    pintar("/listarusuario",["Id Usuario","Nombre Usuario","Persona","Tipo Rol"],
        ["Idusuario","Nombreusuario","Nombrepersona","Nombretiporol"],"divTabla",true,true,"Idusuario",
        undefined,true,false,true,function(){
            callback()
        });
}

function AbrirSubPopup(nombre){
    if (nombre == "TipoRol") {
        document.getElementById("lbltituloSubPopup").innerHTML="Buscar Tipo Rol"
        fetchGet("/listartiporol",function(rpta){
            pintarSubPopup(rpta,["Id Tipo Rol","Nombre"],
                ["Idtiporol","Nombre"],"Idtiporol","Nombre")
        });  
    }else if(nombre == "Persona"){
        document.getElementById("lbltituloSubPopup").innerHTML="Buscar Persona"
        fetchGet("/listarpersonasinusuario",function(rpta){
            pintarSubPopup(rpta,["Id Persona","Nombre"],
                ["Idpersona","Nombrecompleto"],"Idpersona","Nombrecompleto")
        });
    }
}

function AsignarValores(id,nombre){
    document.getElementById("btncerrarSubPopup").click()
    var titulo = document.getElementById("lbltituloSubPopup").innerHTML
    if(titulo == "Buscar Tipo Rol") {
        set("txtidrol",id)
        set("txtnombrerol",nombre)
    }else if(titulo == "Buscar Persona"){
        set("txtidpersona",id)
        set("txtnombrepersona",nombre) 
    }
}

function GuardarDatos(){
   var objetoUsuario = {
        Idusuario:get("txtidusuario")=="" ? 0 : get("txtidusuario") * 1,
        Nombreusuario:get("txtnombreusuario"),
        Contra:get("txtcontra"),
        Idpersona:get("txtidpersona") * 1,
        Idtiporol:get("txtidrol") * 1
   }
    fetchPost("/guardarusuario",objetoUsuario,true,function(){
      alerta()
      document.getElementById("btncerrar").click()
      socket.send("guardarusuario")
   })

   //fetchPost("/guardarusuario",objetoUsuario)
}

function MostrarOpcion(){
    document.getElementById("divContra").style.display="block"
    document.getElementById("divPersona").style.display="block"
}

function Recuperar(id){
    document.getElementById("divContra").style.display="none"
    document.getElementById("divPersona").style.display="none"
    set("txtcontra","1234")
    //set("txtidpersona","1")

    fetchGet("/obtenerusuario/"+id,function(res){
        sets(["txtidusuario","txtnombreusuario","txtidpersona",
    "txtnombrepersona","txtidrol","txtnombrerol"],[res.Idusuario,
            res.Nombreusuario,res.Idpersona,res.Nombrepersona,
        res.Idtiporol,res.Nombretiporol])
    })
}

function Eliminar(id){

    fetchDelete("/usuario/eliminar/"+id,true,function(){
        alerta()
        socket.send("eliminarusuario")
    })
    //fetchDelete("/usuario/eliminar/"+id)
}

