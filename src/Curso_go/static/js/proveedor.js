var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    listar(() => {})
    llenarMenu()
    llenarComboPais()
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

socket.onmessage = function(e){
    var data = e.data
    if(data == "guardarproveedor" || data == "eliminarproveedor"){
        
         var indiceActual=indiceActualFuncion("tabla")
          setTimeout(() => {          
            listar(()=>{
                RecuperarPaginaActual("tabla",indiceActual)
            })
            },100)
    }else if(data == "guardarpais"){
        setTimeout(() => { 
            llenarComboPais()
        },100)

    }
}

function llenarComboPais(){
    pintarCombo("/listarpais","Nombre","Idpais","cbopais")
    pintarCombo("/listarpais","Nombre","Idpais","cboPaisBuscar")
}

function listar(callback){
    pintar("/listarproveedor",["Id Proveedor","Nombre","Telefono","Nombre Pais"],
        ["Idproveedor","Nombre","Telefono","Nombrepais"],"divTabla",true,true,"Idproveedor",
        undefined,true,false,true,function(){
            callback()
        })
        llenarComboPais()   
}

function FiltarProveedor(){
    var idpais = document.getElementById("cboPaisBuscar").value
    if(idpais == "") {
        listar()
    }else {
    pintar("/filtrarproveedor/"+idpais,["Id Proveedor","Nombre","Telefono","Nombre Pais"],
        ["Idproveedor","Nombre","Telefono","Nombrepais"],"divTabla",true,true,"Idproveedor",
        undefined,true,false,true,function(){
            callback()
        })
    }
}

function Recuperar(id) {

    fetchGet("/obtenerproveedor/"+id,function(res){
        sets(["txtidproveedor","txtnombre","txtdireccion","txttelefono","txtemail",
            "txtrepresentante","txtcelular","cbopais","txtruc"],
        [res.Idproveedor,res.Nombre,res.Direccion,res.Telefono,res.Email,res.Representante,
            res.Celular,res.Idpais,res.Ruc])
    })
    
}

function GuardarDatos(){
    const objProveedor={
        Idproveedor:get("txtidproveedor")=="" ? 0 : get("txtidproveedor") * 1,
        Nombre:get("txtnombre"),
        Direccion:get("txtdireccion"),
        Telefono:get("txttelefono"),
        Email:get("txtemail"),
        Representante:get("txtrepresentante"),
        Celular:get("txtcelular"),
        Idpais:get("cbopais") * 1,
        Ruc:get("txtruc")
    }
   fetchPost("/guardarproveedor",objProveedor,true,function(){
        limpiar();
        document.getElementById("btncerrar").click()
        socket.send("guardarproveedor")
   })
}

function Eliminar(id){

    fetchDelete("/proveedor/eliminar/"+id,true,function(){
        alerta()
        socket.send("eliminarproveedor")
    })
    //fetchDelete("/proveedor/eliminar/"+id)
}